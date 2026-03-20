package service

import (
	"context"

	pb "review-o/api/operation/v1"
	"review-o/internal/biz"
)

type OperationService struct {
	pb.UnimplementedOperationServer
	uc *biz.OperationUsecase
}

func NewOperationService(uc *biz.OperationUsecase) *OperationService {
	return &OperationService{uc: uc}
}

func (s *OperationService) AuditReview(ctx context.Context, req *pb.AuditReviewRequest) (*pb.AuditReviewReply, error) {
	err := s.uc.AuditReview(ctx, &biz.AuditReviewParam{
		ReviewID:  req.GetReviewID(),
		Status:    int(req.GetStatus()),
		OpReason:  req.GetOpReason(),
		OpRemarks: req.GetOpRemarks(),
		OpUser:    req.GetOpUser(),
	})
	return &pb.AuditReviewReply{}, err
}
func (s *OperationService) AuditAppeal(ctx context.Context, req *pb.AuditAppealRequest) (*pb.AuditAppealReply, error) {
	err := s.uc.AuditAppeal(ctx, &biz.AuditAppealParam{
		AppealID:  req.GetAppealID(),
		ReviewID:  req.GetReviewID(),
		Status:    int(req.GetStatus()),
		OpReason:  req.GetOpReason(),
		OpRemarks: req.GetOpRemarks(),
		OpUser:    req.GetOpUser(),
	})
	return &pb.AuditAppealReply{}, err
}

func (s *OperationService) GetReview(ctx context.Context, reviewID int64) (*biz.ReviewInfo, error) {
	return s.uc.GetReview(ctx, reviewID)
}

func (s *OperationService) ListPendingReviews(ctx context.Context, page, size int32) ([]*biz.ReviewInfo, error) {
	return s.uc.ListPendingReviews(ctx, page, size)
}
