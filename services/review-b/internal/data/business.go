package data

import (
	"context"

	"review-b/internal/biz"
	v1 "review-service/api/review/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type businessRepo struct {
	data *Data
	log  *log.Helper
}

// NewBusinessRepo .
func NewBusinessRepo(data *Data, logger log.Logger) biz.BusinessRepo {
	return &businessRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *businessRepo) Reply(ctx context.Context, param *biz.ReplyParam) (int64, error) {
	r.log.WithContext(ctx).Infof("[data] Reply, param:%v", param)
	// 之前我们都是写操作数据库
	// 而现在我们需要的是通过RPC调用其他的服务
	ret, err := r.data.rc.ReplyReview(ctx, &v1.ReplyReviewRequest{
		ReviewID:  param.ReviewID,
		StoreID:   param.StoreID,
		Content:   param.Content,
		PicInfo:   param.PicInfo,
		VideoInfo: param.VideoInfo,
	})
	r.log.WithContext(ctx).Debugf("ReplyReview return, ret:%v err:%v", ret, err)
	if err != nil {
		return 0, err
	}
	return ret.GetReplyID(), nil
}

func (r *businessRepo) Appeal(ctx context.Context, param *biz.AppealParam) (int64, error) {
	r.log.WithContext(ctx).Infof("[data] Appeal, param:%v", param)
	ret, err := r.data.rc.AppealReview(ctx, &v1.AppealReviewRequest{
		ReviewID:  param.ReviewID,
		StoreID:   param.StoreID,
		Reason:    param.Reason,
		Content:   param.Content,
		PicInfo:   param.PicInfo,
		VideoInfo: param.VideoInfo,
	})
	r.log.WithContext(ctx).Debugf("AppealReview return, ret:%v err:%v", ret, err)
	if err != nil {
		return 0, err
	}
	return ret.GetAppealID(), nil
}

func (r *businessRepo) ListReviewByStoreID(ctx context.Context, storeID int64, page, size int32) ([]*biz.ReviewInfo, error) {
	r.log.WithContext(ctx).Infof("[data] ListReviewByStoreID, storeID:%d page:%d size:%d", storeID, page, size)
	ret, err := r.data.rc.ListReviewByStoreID(ctx, &v1.ListReviewByStoreIDRequest{
		StoreID: storeID,
		Page:    page,
		Size:    size,
	})
	if err != nil {
		return nil, err
	}
	list := make([]*biz.ReviewInfo, 0, len(ret.List))
	for _, item := range ret.List {
		list = append(list, &biz.ReviewInfo{
			ReviewID:     item.ReviewID,
			UserID:       item.UserID,
			OrderID:      item.OrderID,
			Score:        item.Score,
			ServiceScore: item.ServiceScore,
			ExpressScore: item.ExpressScore,
			Content:      item.Content,
			PicInfo:      item.PicInfo,
			VideoInfo:    item.VideoInfo,
			Status:       item.Status,
		})
	}
	return list, nil
}

func (r *businessRepo) GetReview(ctx context.Context, reviewID int64) (*biz.ReviewInfo, error) {
	r.log.WithContext(ctx).Infof("[data] GetReview, reviewID:%d", reviewID)
	ret, err := r.data.rc.GetReview(ctx, &v1.GetReviewRequest{
		ReviewID: reviewID,
	})
	r.log.WithContext(ctx).Debugf("GetReview return, ret:%v err:%v", ret, err)
	if err != nil {
		return nil, err
	}
	if ret.Data == nil {
		return nil, nil
	}
	return &biz.ReviewInfo{
		ReviewID:     ret.Data.ReviewID,
		UserID:       ret.Data.UserID,
		OrderID:      ret.Data.OrderID,
		Score:        ret.Data.Score,
		ServiceScore: ret.Data.ServiceScore,
		ExpressScore: ret.Data.ExpressScore,
		Content:      ret.Data.Content,
		PicInfo:      ret.Data.PicInfo,
		VideoInfo:    ret.Data.VideoInfo,
		Status:       ret.Data.Status,
	}, nil
}
