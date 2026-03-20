package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

// AuditReviewParam 审核评价的参数
type AuditReviewParam struct {
	ReviewID  int64
	Status    int
	OpReason  string
	OpRemarks string
	OpUser    string
}

// AuditAppealParam 审核申诉的参数
type AuditAppealParam struct {
	AppealID  int64
	ReviewID  int64
	StoreID   int64
	Status    int
	OpReason  string
	OpRemarks string
	OpUser    string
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

// OperationRepo is a Operation repo.
type OperationRepo interface {
	AuditReview(context.Context, *AuditReviewParam) error
	AuditAppeal(context.Context, *AuditAppealParam) error
	GetReview(context.Context, int64) (*ReviewInfo, error)
	ListPendingReviews(context.Context, int32, int32) ([]*ReviewInfo, error)
}

// OperationUsecase is a Operation usecase.
type OperationUsecase struct {
	repo OperationRepo
	log  *log.Helper
}

// NewGreeterUsecase new a Greeter usecase.
func NewOperationUsecase(repo OperationRepo, logger log.Logger) *OperationUsecase {
	return &OperationUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *OperationUsecase) AuditReview(ctx context.Context, param *AuditReviewParam) error {
	uc.log.WithContext(ctx).Infof("AuditReview，param:%v", param)
	return uc.repo.AuditReview(ctx, param)
}

func (uc *OperationUsecase) AuditAppeal(ctx context.Context, param *AuditAppealParam) error {
	uc.log.WithContext(ctx).Infof("AuditAppeal,param:%v", param)
	return uc.repo.AuditAppeal(ctx, param)
}

func (uc *OperationUsecase) GetReview(ctx context.Context, reviewID int64) (*ReviewInfo, error) {
	uc.log.WithContext(ctx).Infof("GetReview, reviewID:%d", reviewID)
	return uc.repo.GetReview(ctx, reviewID)
}

func (uc *OperationUsecase) ListPendingReviews(ctx context.Context, page, size int32) ([]*ReviewInfo, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 10
	}
	return uc.repo.ListPendingReviews(ctx, page, size)
}
