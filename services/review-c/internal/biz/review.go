package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

// CreateReviewParam 创建评价的参数
type CreateReviewParam struct {
	UserID       int64
	OrderID      int64
	StoreID      int64
	Score        int32
	ServiceScore int32
	ExpressScore int32
	Content      string
	PicInfo      string
	VideoInfo    string
	Anonymous    bool
}

type ReviewInfo struct {
	ReviewID     int64
	UserID       int64
	OrderID      int64
	Score        int32
	ServiceScore int32
	ExpressScore int32
	Content      string
	PicInfo      string
	VideoInfo    string
	Status       int32
}

// ReviewRepo 评价仓库接口
type ReviewRepo interface {
	CreateReview(context.Context, *CreateReviewParam) (int64, error)
	GetReview(context.Context, int64) (*ReviewInfo, error)
	ListReviewByUserID(context.Context, int64, int32, int32) ([]*ReviewInfo, error)
	ListReviewByStoreID(context.Context, int64, int32, int32) ([]*ReviewInfo, error)
}

// ReviewUsecase 评价用例
type ReviewUsecase struct {
	repo ReviewRepo
	log  *log.Helper
}

// NewReviewUsecase 创建评价用例
func NewReviewUsecase(repo ReviewRepo, logger log.Logger) *ReviewUsecase {
	return &ReviewUsecase{repo: repo, log: log.NewHelper(logger)}
}

// CreateReview 创建评价
func (uc *ReviewUsecase) CreateReview(ctx context.Context, param *CreateReviewParam) (int64, error) {
	uc.log.WithContext(ctx).Infof("CreateReview, param:%v", param)
	return uc.repo.CreateReview(ctx, param)
}

// GetReview 获取评价详情
func (uc *ReviewUsecase) GetReview(ctx context.Context, reviewID int64) (*ReviewInfo, error) {
	uc.log.WithContext(ctx).Infof("GetReview, reviewID:%d", reviewID)
	return uc.repo.GetReview(ctx, reviewID)
}

// ListReviewByUserID 查询用户评价列表
func (uc *ReviewUsecase) ListReviewByUserID(ctx context.Context, userID int64, page, size int32) ([]*ReviewInfo, error) {
	uc.log.WithContext(ctx).Infof("ListReviewByUserID, userID:%d page:%d size:%d", userID, page, size)
	return uc.repo.ListReviewByUserID(ctx, userID, page, size)
}

// ListReviewByStoreID 查询店铺评价列表
func (uc *ReviewUsecase) ListReviewByStoreID(ctx context.Context, storeID int64, page, size int32) ([]*ReviewInfo, error) {
	uc.log.WithContext(ctx).Infof("ListReviewByStoreID, storeID:%d page:%d size:%d", storeID, page, size)
	return uc.repo.ListReviewByStoreID(ctx, storeID, page, size)
}
