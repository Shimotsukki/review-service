package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"review-service/internal/biz"
	"review-service/internal/data/model"
	"review-service/internal/data/query"
	"review-service/pkg/snowflake"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const cacheTTL = 5 * time.Minute

type reviewRepo struct {
	data *Data
	log  *log.Helper
}

// NewReviewRepo .
func NewReviewRepo(data *Data, logger log.Logger) biz.ReviewRepo {
	return &reviewRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *reviewRepo) SaveReview(ctx context.Context, review *model.ReviewInfo) (*model.ReviewInfo, error) {
	err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Save(review)
	if err != nil {
		return nil, err
	}
	r.invalidateReviewCache(ctx, review.ReviewID, review.UserID, review.StoreID)
	return review, nil
}

// GetReviewByOrderID 根据订单ID查询评价
func (r *reviewRepo) GetReviewByOrderID(ctx context.Context, orderID int64) ([]*model.ReviewInfo, error) {
	return r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.OrderID.Eq(orderID)).
		Find()
}

// GetReview 三级降级：Redis → ES → MySQL
func (r *reviewRepo) GetReview(ctx context.Context, reviewID int64) (*model.ReviewInfo, error) {
	key := fmt.Sprintf("review:detail:%d", reviewID)

	// 1. Redis
	if data, err := r.getDataFromCache(ctx, key); err == nil {
		ret := new(model.ReviewInfo)
		if unmarshalErr := json.Unmarshal(data, ret); unmarshalErr == nil {
			return ret, nil
		}
	}

	// 2. ES
	ret, err := r.getReviewFromES(ctx, reviewID)
	if err == nil && ret != nil {
		if b, err := json.Marshal(ret); err == nil {
			_ = r.setCache(ctx, key, b)
		}
		return ret, nil
	}
	if err != nil {
		r.log.WithContext(ctx).Warnf("GetReview from ES failed, falling back to MySQL: %v", err)
	}

	// 3. MySQL 兜底
	ret, err = r.getReviewFromMySQL(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	if ret != nil {
		if b, err := json.Marshal(ret); err == nil {
			_ = r.setCache(ctx, key, b)
		}
	}
	return ret, nil
}

// SaveReply 保存评价回复
func (r *reviewRepo) SaveReply(ctx context.Context, reply *model.ReviewReplyInfo) (*model.ReviewReplyInfo, error) {
	review, err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(reply.ReviewID)).
		First()
	if err != nil {
		return nil, err
	}
	if review.HasReply == 1 {
		return nil, errors.New("该评价已回复")
	}
	if review.StoreID != reply.StoreID {
		return nil, errors.New("水平越权")
	}

	err = r.data.query.Transaction(func(tx *query.Query) error {
		if err := tx.ReviewReplyInfo.
			WithContext(ctx).
			Save(reply); err != nil {
			r.log.WithContext(ctx).Errorf("SaveReply create reply fail, err:%v", err)
			return err
		}
		if _, err := tx.ReviewInfo.
			WithContext(ctx).
			Where(tx.ReviewInfo.ReviewID.Eq(reply.ReviewID)).
			Update(tx.ReviewInfo.HasReply, 1); err != nil {
			r.log.WithContext(ctx).Errorf("SaveReply update review fail, err:%v", err)
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	r.invalidateReviewCache(ctx, reply.ReviewID, review.UserID, review.StoreID)
	return reply, nil
}

// GetReviewReply 获取评价回复
func (r *reviewRepo) GetReviewReply(ctx context.Context, reviewID int64) (*model.ReviewReplyInfo, error) {
	return r.data.query.ReviewReplyInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewReplyInfo.ReviewID.Eq(reviewID)).
		First()
}

// AuditReview 审核评价（运营对用户的评价进行审核）
func (r *reviewRepo) AuditReview(ctx context.Context, param *biz.AuditParam) error {
	review, err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(param.ReviewID)).
		First()
	if err != nil {
		return err
	}

	_, err = r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(param.ReviewID)).
		Updates(map[string]interface{}{
			"status":     param.Status,
			"op_user":    param.OpUser,
			"op_reason":  param.OpReason,
			"op_remarks": param.OpRemarks,
		})
	if err != nil {
		return err
	}

	r.invalidateReviewCache(ctx, param.ReviewID, review.UserID, review.StoreID)
	return nil
}

// AppealReview 申诉评价（商家对用户评价进行申诉）
func (r *reviewRepo) AppealReview(ctx context.Context, param *biz.AppealParam) (*model.ReviewAppealInfo, error) {
	ret, err := r.data.query.ReviewAppealInfo.
		WithContext(ctx).
		Where(
			query.ReviewAppealInfo.ReviewID.Eq(param.ReviewID),
			query.ReviewAppealInfo.StoreID.Eq(param.StoreID),
		).First()
	r.log.Debugf("AppealReview query, ret:%v err:%v", ret, err)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil && ret.Status > 10 {
		return nil, errors.New("该评价已有审核过的申诉记录")
	}

	appeal := &model.ReviewAppealInfo{
		ReviewID:  param.ReviewID,
		StoreID:   param.StoreID,
		Status:    10,
		Reason:    param.Reason,
		Content:   param.Content,
		PicInfo:   param.PicInfo,
		VideoInfo: param.VideoInfo,
	}
	if ret != nil {
		appeal.AppealID = ret.AppealID
	} else {
		appeal.AppealID = snowflake.GenID()
	}
	err = r.data.query.ReviewAppealInfo.
		WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "review_id"},
			},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"status":     appeal.Status,
				"content":    appeal.Content,
				"reason":     appeal.Reason,
				"pic_info":   appeal.PicInfo,
				"video_info": appeal.VideoInfo,
			}),
		}).
		Create(appeal)
	r.log.Debugf("AppealReview, err:%v", err)
	if err != nil {
		return nil, err
	}

	r.invalidateReviewCacheByID(ctx, param.ReviewID)
	return appeal, nil
}

// AuditAppeal 审核申诉（运营对商家的申诉进行审核，审核通过会隐藏该评价）
func (r *reviewRepo) AuditAppeal(ctx context.Context, param *biz.AuditAppealParam) error {
	review, err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(param.ReviewID)).
		First()
	if err != nil {
		return err
	}

	err = r.data.query.Transaction(func(tx *query.Query) error {
		if _, err := tx.ReviewAppealInfo.
			WithContext(ctx).
			Where(r.data.query.ReviewAppealInfo.AppealID.Eq(param.AppealID)).
			Updates(map[string]interface{}{
				"status":  param.Status,
				"op_user": param.OpUser,
			}); err != nil {
			return err
		}
		if param.Status == 20 {
			if _, err := tx.ReviewInfo.WithContext(ctx).
				Where(tx.ReviewInfo.ReviewID.Eq(param.ReviewID)).
				Update(tx.ReviewInfo.Status, 40); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	r.invalidateReviewCache(ctx, param.ReviewID, review.UserID, review.StoreID)
	return nil
}

// ListReviewByUserID 根据userID查询所有评价
func (r *reviewRepo) ListReviewByUserID(ctx context.Context, userID int64, offset, limit int) ([]*model.ReviewInfo, error) {
	return r.getDataByDimension(ctx, "user", userID, offset, limit)
}

// ListReviewByStoreID 根据storeID 分页查询评价
func (r *reviewRepo) ListReviewByStoreID(ctx context.Context, storeID int64, offset, limit int) ([]*model.ReviewInfo, error) {
	return r.getDataByDimension(ctx, "store", storeID, offset, limit)
}

// ==================== 读链路：Redis → ES → MySQL ====================

var g singleflight.Group

// getDataByDimension 三级降级带缓存查询：Redis → ES → MySQL，singleflight 合并并发。
func (r *reviewRepo) getDataByDimension(ctx context.Context, dimension string, id int64, offset, limit int) ([]*model.ReviewInfo, error) {
	key := fmt.Sprintf("review:%s:%d:%d:%d", dimension, id, offset, limit)

	v, err, shared := g.Do(key, func() (interface{}, error) {
		// 1. Redis
		if b, err := r.getDataFromCache(ctx, key); err == nil {
			var list []*model.ReviewInfo
			if unmarshalErr := json.Unmarshal(b, &list); unmarshalErr == nil {
				return list, nil
			}
		} else if !errors.Is(err, redis.Nil) {
			return nil, err
		}

		// 2. ES
		list, err := r.getListFromES(ctx, dimension, id, offset, limit)
		if err == nil {
			r.cacheList(ctx, key, list)
			return list, nil
		}
		r.log.WithContext(ctx).Warnf("ES query failed, falling back to MySQL: %v", err)

		// 3. MySQL 兜底
		list, err = r.getListFromMySQL(ctx, dimension, id, offset, limit)
		if err != nil {
			return nil, err
		}
		r.cacheList(ctx, key, list)
		return list, nil
	})
	r.log.Debugf("singleflight ret: v:%v err:%v shared:%v\n", v, err, shared)
	if err != nil {
		return nil, err
	}
	return v.([]*model.ReviewInfo), nil
}

func (r *reviewRepo) cacheList(ctx context.Context, key string, list []*model.ReviewInfo) {
	if b, err := json.Marshal(list); err == nil {
		_ = r.setCache(ctx, key, b)
	}
}

// getDataFromCache 读缓存
func (r *reviewRepo) getDataFromCache(ctx context.Context, key string) ([]byte, error) {
	r.log.Debugf("getDataFromCache key:%v\n", key)
	return r.data.rdb.Get(ctx, key).Bytes()
}

// setCache 设置缓存
func (r *reviewRepo) setCache(ctx context.Context, key string, data []byte) error {
	return r.data.rdb.Set(ctx, key, data, cacheTTL).Err()
}

// getListFromES 从 ES 查询指定维度数据，返回 model.ReviewInfo 列表。
func (r *reviewRepo) getListFromES(ctx context.Context, dimension string, id int64, offset, limit int) ([]*model.ReviewInfo, error) {
	filterField := ""
	filters := make([]types.Query, 0, 2)
	switch dimension {
	case "store":
		filterField = "store_id"
		filters = append(filters, types.Query{
			Term: map[string]types.TermQuery{
				"status": {Value: 20},
			},
		})
	case "user":
		filterField = "user_id"
	default:
		return nil, errors.New("unsupported dimension")
	}
	filters = append(filters, types.Query{
		Term: map[string]types.TermQuery{
			filterField: {Value: id},
		},
	})

	resp, err := r.data.es.Search().
		Index("review").
		From(offset).
		Size(limit).
		Query(&types.Query{
			Bool: &types.BoolQuery{
				Filter: filters,
			},
		}).
		Do(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]*model.ReviewInfo, 0, len(resp.Hits.Hits))
	for _, hit := range resp.Hits.Hits {
		doc := &esReviewDoc{}
		if err := json.Unmarshal(hit.Source_, doc); err != nil {
			r.log.Errorf("json.Unmarshal hit.Source_ failed: %v", err)
			continue
		}
		list = append(list, doc.toModel())
	}
	return list, nil
}

// getListFromMySQL 从 MySQL 查询指定维度数据（ES 不可用时的降级兜底）。
func (r *reviewRepo) getListFromMySQL(ctx context.Context, dimension string, id int64, offset, limit int) ([]*model.ReviewInfo, error) {
	q := r.data.query.ReviewInfo.WithContext(ctx)
	switch dimension {
	case "store":
		q = q.Where(r.data.query.ReviewInfo.StoreID.Eq(id), r.data.query.ReviewInfo.Status.Eq(20))
	case "user":
		q = q.Where(r.data.query.ReviewInfo.UserID.Eq(id))
	default:
		return nil, errors.New("unsupported dimension")
	}
	return q.Offset(offset).Limit(limit).Find()
}

// myTime handles ES's non-standard datetime format "2006-01-02 15:04:05".
type myTime time.Time

func (t *myTime) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	tmp, err := time.Parse(time.DateTime, s)
	if err != nil {
		return err
	}
	*t = myTime(tmp)
	return nil
}

// esReviewDoc is the internal ES document DTO used only for JSON deserialization.
// ES stores integer fields as strings, so ,string tags are required here.
type esReviewDoc struct {
	ID           int64  `json:"id,string"`
	ReviewID     int64  `json:"review_id,string"`
	UserID       int64  `json:"user_id,string"`
	OrderID      int64  `json:"order_id,string"`
	StoreID      int64  `json:"store_id,string"`
	SkuID        int64  `json:"sku_id,string"`
	SpuID        int64  `json:"spu_id,string"`
	Score        int32  `json:"score,string"`
	ServiceScore int32  `json:"service_score,string"`
	ExpressScore int32  `json:"express_score,string"`
	HasMedia     int32  `json:"has_media,string"`
	Anonymous    int32  `json:"anonymous,string"`
	Status       int32  `json:"status,string"`
	IsDefault    int32  `json:"is_default,string"`
	HasReply     int32  `json:"has_reply,string"`
	Version      int32  `json:"version,string"`
	Content      string `json:"content"`
	PicInfo      string `json:"pic_info"`
	VideoInfo    string `json:"video_info"`
	Tags         string `json:"tags"`
	CreateBy     string `json:"create_by"`
	UpdateBy     string `json:"update_by"`
	CreateAt     myTime `json:"create_at"`
	UpdateAt     myTime `json:"update_at"`
}

func (d *esReviewDoc) toModel() *model.ReviewInfo {
	return &model.ReviewInfo{
		ID:           d.ID,
		ReviewID:     d.ReviewID,
		UserID:       d.UserID,
		OrderID:      d.OrderID,
		StoreID:      d.StoreID,
		SkuID:        d.SkuID,
		SpuID:        d.SpuID,
		Score:        d.Score,
		ServiceScore: d.ServiceScore,
		ExpressScore: d.ExpressScore,
		HasMedia:     d.HasMedia,
		Anonymous:    d.Anonymous,
		Status:       d.Status,
		IsDefault:    d.IsDefault,
		HasReply:     d.HasReply,
		Version:      d.Version,
		Content:      d.Content,
		PicInfo:      d.PicInfo,
		VideoInfo:    d.VideoInfo,
		Tags:         d.Tags,
		CreateBy:     d.CreateBy,
		UpdateBy:     d.UpdateBy,
		CreateAt:     time.Time(d.CreateAt),
		UpdateAt:     time.Time(d.UpdateAt),
	}
}

// getReviewFromES 按 reviewID 从 ES 精确查询单条评价。
func (r *reviewRepo) getReviewFromES(ctx context.Context, reviewID int64) (*model.ReviewInfo, error) {
	resp, err := r.data.es.Search().
		Index("review").
		Size(1).
		Query(&types.Query{
			Bool: &types.BoolQuery{
				Filter: []types.Query{
					{
						Term: map[string]types.TermQuery{
							"review_id": {Value: reviewID},
						},
					},
				},
			},
		}).
		Do(ctx)
	if err != nil {
		return nil, err
	}
	if len(resp.Hits.Hits) == 0 {
		return nil, nil
	}
	doc := &esReviewDoc{}
	if err := json.Unmarshal(resp.Hits.Hits[0].Source_, doc); err != nil {
		return nil, err
	}
	return doc.toModel(), nil
}

// getReviewFromMySQL 按 reviewID 从 MySQL 查询单条评价（ES 不可用时的降级兜底）。
func (r *reviewRepo) getReviewFromMySQL(ctx context.Context, reviewID int64) (*model.ReviewInfo, error) {
	ret, err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(reviewID)).
		First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return ret, err
}

// ==================== 缓存失效 ====================

// invalidateReviewCache 精确失效指定评价的所有相关缓存。
func (r *reviewRepo) invalidateReviewCache(ctx context.Context, reviewID, userID, storeID int64) {
	if err := r.data.rdb.Del(ctx, fmt.Sprintf("review:detail:%d", reviewID)).Err(); err != nil {
		r.log.WithContext(ctx).Warnf("delete detail cache failed: %v", err)
	}
	r.deleteCacheByPattern(ctx, fmt.Sprintf("review:user:%d:*", userID))
	r.deleteCacheByPattern(ctx, fmt.Sprintf("review:store:%d:*", storeID))
}

// invalidateReviewCacheByID 通过 reviewID 查询关联 IDs 后失效缓存（写操作中无法直接获取 userID/storeID 时使用）。
func (r *reviewRepo) invalidateReviewCacheByID(ctx context.Context, reviewID int64) {
	review, err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(reviewID)).
		First()
	if err != nil {
		r.log.WithContext(ctx).Warnf("query review for cache invalidation failed: %v", err)
		_ = r.data.rdb.Del(ctx, fmt.Sprintf("review:detail:%d", reviewID)).Err()
		return
	}
	r.invalidateReviewCache(ctx, reviewID, review.UserID, review.StoreID)
}

// deleteCacheByPattern 按通配符模式批量删除 Redis 缓存 key。
func (r *reviewRepo) deleteCacheByPattern(ctx context.Context, pattern string) {
	var cursor uint64
	for {
		keys, next, err := r.data.rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			r.log.WithContext(ctx).Warnf("scan cache keys failed, pattern:%s err:%v", pattern, err)
			return
		}
		if len(keys) > 0 {
			if err := r.data.rdb.Del(ctx, keys...).Err(); err != nil {
				r.log.WithContext(ctx).Warnf("delete cache keys failed, keys:%v err:%v", keys, err)
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
}
