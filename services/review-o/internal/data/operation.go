package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"review-o/internal/biz"
	reviewv1 "review-service/api/review/v1"

	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
)

const pendingReviewCacheTTL = 10 * time.Second

type operationRepo struct {
	data *Data
	log  *log.Helper
}

// NewOperationRepo .
func NewOperationRepo(data *Data, logger log.Logger) biz.OperationRepo {
	return &operationRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *operationRepo) AuditReview(ctx context.Context, param *biz.AuditReviewParam) error {
	r.log.WithContext(ctx).Infof("AuditReview, param:%v", param)
	ret, err := r.data.rc.AuditReview(ctx, &reviewv1.AuditReviewRequest{
		ReviewID:  param.ReviewID,
		Status:    int32(param.Status),
		OpUser:    param.OpUser,
		OpReason:  param.OpReason,
		OpRemarks: &param.OpRemarks,
	})
	r.log.WithContext(ctx).Debugf("AuditReview reply ret: %v, err:%v", ret, err)
	if err == nil {
		if cacheErr := r.clearPendingReviewCache(ctx); cacheErr != nil {
			r.log.WithContext(ctx).Warnf("clear pending review cache failed: %v", cacheErr)
		}
	}
	return err
}

func (r *operationRepo) AuditAppeal(ctx context.Context, param *biz.AuditAppealParam) error {
	r.log.WithContext(ctx).Infof("AuditReview, param:%v", param)
	ret, err := r.data.rc.AuditAppeal(ctx, &reviewv1.AuditAppealRequest{
		AppealID:  param.AppealID,
		ReviewID:  param.ReviewID,
		Status:    int32(param.Status),
		OpUser:    param.OpUser,
		OpRemarks: &param.OpRemarks,
	})
	r.log.WithContext(ctx).Debugf("AuditReview reply ret: %v, err:%v", ret, err)
	if err == nil {
		if cacheErr := r.clearPendingReviewCache(ctx); cacheErr != nil {
			r.log.WithContext(ctx).Warnf("clear pending review cache failed: %v", cacheErr)
		}
	}
	return err
}

func (r *operationRepo) GetReview(ctx context.Context, reviewID int64) (*biz.ReviewInfo, error) {
	ret, err := r.data.rc.GetReview(ctx, &reviewv1.GetReviewRequest{ReviewID: reviewID})
	if err != nil {
		return nil, err
	}
	item := ret.GetData()
	return &biz.ReviewInfo{
		ReviewID:     item.GetReviewID(),
		UserID:       item.GetUserID(),
		OrderID:      item.GetOrderID(),
		Score:        item.GetScore(),
		ServiceScore: item.GetServiceScore(),
		ExpressScore: item.GetExpressScore(),
		Content:      item.GetContent(),
		PicInfo:      item.GetPicInfo(),
		VideoInfo:    item.GetVideoInfo(),
		Status:       item.GetStatus(),
	}, nil
}

func (r *operationRepo) ListPendingReviews(ctx context.Context, page, size int32) ([]*biz.ReviewInfo, error) {
	cacheKey := fmt.Sprintf("o:pending_reviews:%d:%d", page, size)
	if b, err := r.data.rdb.Get(ctx, cacheKey).Bytes(); err == nil {
		var cached []*biz.ReviewInfo
		if unmarshalErr := json.Unmarshal(b, &cached); unmarshalErr == nil {
			return cached, nil
		}
	} else if err != redis.Nil {
		r.log.WithContext(ctx).Warnf("read pending review cache failed: %v", err)
	}

	offset := int((page - 1) * size)
	resp, err := r.data.es.Search().
		Index(r.data.esIndex).
		From(offset).
		Size(int(size)).
		Query(&types.Query{
			Bool: &types.BoolQuery{
				Filter: []types.Query{
					{
						Term: map[string]types.TermQuery{
							"status": {Value: 10},
						},
					},
				},
			},
		}).
		Do(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]*biz.ReviewInfo, 0, len(resp.Hits.Hits))
	for _, hit := range resp.Hits.Hits {
		tmp := new(biz.ReviewInfo)
		if err := json.Unmarshal(hit.Source_, tmp); err != nil {
			r.log.WithContext(ctx).Warnf("unmarshal pending review from es failed: %v", err)
			continue
		}
		list = append(list, tmp)
	}
	if b, err := json.Marshal(list); err == nil {
		_ = r.data.rdb.Set(ctx, cacheKey, b, pendingReviewCacheTTL).Err()
	}
	return list, nil
}

func (r *operationRepo) clearPendingReviewCache(ctx context.Context) error {
	var cursor uint64
	for {
		keys, next, err := r.data.rdb.Scan(ctx, cursor, "o:pending_reviews:*", 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := r.data.rdb.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}
