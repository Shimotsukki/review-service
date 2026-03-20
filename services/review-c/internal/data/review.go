package data

import (
	"context"

	"review-c/internal/biz"
	v1 "review-service/api/review/v1"

	"github.com/go-kratos/kratos/v2/log"
)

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

func (r *reviewRepo) CreateReview(ctx context.Context, param *biz.CreateReviewParam) (int64, error) {
	r.log.WithContext(ctx).Infof("[data] CreateReview, param:%v", param)
	ret, err := r.data.rc.CreateReview(ctx, &v1.CreateReviewRequest{
		UserID:       param.UserID,
		OrderID:      param.OrderID,
		StoreID:      param.StoreID,
		Score:        param.Score,
		ServiceScore: param.ServiceScore,
		ExpressScore: param.ExpressScore,
		Content:      param.Content,
		PicInfo:      param.PicInfo,
		VideoInfo:    param.VideoInfo,
		Anonymous:    param.Anonymous,
	})
	r.log.WithContext(ctx).Debugf("CreateReview return, ret:%v err:%v", ret, err)
	if err != nil {
		return 0, err
	}
	return ret.GetReviewID(), nil
}

func (r *reviewRepo) GetReview(ctx context.Context, reviewID int64) (*biz.ReviewInfo, error) {
	r.log.WithContext(ctx).Infof("[data] GetReview, reviewID:%d", reviewID)
	ret, err := r.data.rc.GetReview(ctx, &v1.GetReviewRequest{
		ReviewID: reviewID,
	})
	r.log.WithContext(ctx).Debugf("GetReview return, ret:%v err:%v", ret, err)
	if err != nil {
		return nil, err
	}
	data := ret.GetData()
	if data == nil {
		return nil, nil
	}
	return &biz.ReviewInfo{
		ReviewID:     data.ReviewID,
		UserID:       data.UserID,
		OrderID:      data.OrderID,
		Score:        data.Score,
		ServiceScore: data.ServiceScore,
		ExpressScore: data.ExpressScore,
		Content:      data.Content,
		PicInfo:      data.PicInfo,
		VideoInfo:    data.VideoInfo,
		Status:       data.Status,
	}, nil
}

func (r *reviewRepo) ListReviewByUserID(ctx context.Context, userID int64, page, size int32) ([]*biz.ReviewInfo, error) {
	r.log.WithContext(ctx).Infof("[data] ListReviewByUserID, userID:%d page:%d size:%d", userID, page, size)
	ret, err := r.data.rc.ListReviewByUserID(ctx, &v1.ListReviewByUserIDRequest{
		UserID: userID,
		Page:   page,
		Size:   size,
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

func (r *reviewRepo) ListReviewByStoreID(ctx context.Context, storeID int64, page, size int32) ([]*biz.ReviewInfo, error) {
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
