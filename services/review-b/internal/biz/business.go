package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

type ReplyParam struct {
	ReviewID  int64
	StoreID   int64
	Content   string
	PicInfo   string
	VideoInfo string
}

type AppealParam struct {
	ReviewID  int64
	StoreID   int64
	Reason    string
	Content   string
	PicInfo   string
	VideoInfo string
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

// BusinessRepo is a Greater repo.
type BusinessRepo interface {
	GetReview(context.Context, int64) (*ReviewInfo, error)
	Reply(context.Context, *ReplyParam) (int64, error)
	Appeal(context.Context, *AppealParam) (int64, error)
	ListReviewByStoreID(context.Context, int64, int32, int32) ([]*ReviewInfo, error)
}

// BusinessUsecase is a Greeter usecase.
type BusinessUsecase struct {
	repo BusinessRepo
	log  *log.Helper
}

// NewBusinessUsecase new a Greeter usecase.
func NewBusinessUsecase(repo BusinessRepo, logger log.Logger) *BusinessUsecase {
	return &BusinessUsecase{repo: repo, log: log.NewHelper(logger)}
}

// CreateReply 创建回复
// service层调用此方法
func (uc *BusinessUsecase) CreateReply(ctx context.Context, param *ReplyParam) (int64, error) {
	uc.log.WithContext(ctx).Infof("[biz] CreateReply param:%v", param)
	return uc.repo.Reply(ctx, param)
}

// CreateAppeal 创建申诉
func (uc *BusinessUsecase) CreateAppeal(ctx context.Context, param *AppealParam) (int64, error) {
	uc.log.WithContext(ctx).Infof("[biz] CreateReply param:%v", param)
	return uc.repo.Appeal(ctx, param)
}

func (uc *BusinessUsecase) ListReviewByStoreID(ctx context.Context, storeID int64, page, size int32) ([]*ReviewInfo, error) {
	uc.log.WithContext(ctx).Infof("[biz] ListReviewByStoreID storeID:%d page:%d size:%d", storeID, page, size)
	return uc.repo.ListReviewByStoreID(ctx, storeID, page, size)
}

func (uc *BusinessUsecase) GetReview(ctx context.Context, reviewID int64) (*ReviewInfo, error) {
	uc.log.WithContext(ctx).Infof("[biz] GetReview reviewID:%d", reviewID)
	return uc.repo.GetReview(ctx, reviewID)
}
