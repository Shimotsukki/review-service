package service

import (
	"context"
	"review-b/internal/biz"

	pb "review-service/api/review/v1"
)

type ReviewService struct {
	pb.UnimplementedReviewServer

	uc *biz.BusinessUsecase
}

func NewReviewService(uc *biz.BusinessUsecase) *ReviewService {
	return &ReviewService{uc: uc}
}

// CreateReview C端创建评价
func (s *ReviewService) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.CreateReviewReply, error) {
	// TODO: 实现创建评价逻辑
	return &pb.CreateReviewReply{ReviewID: 1}, nil
}

// GetReview C端获取评价详情
func (s *ReviewService) GetReview(ctx context.Context, req *pb.GetReviewRequest) (*pb.GetReviewReply, error) {
	review, err := s.uc.GetReview(ctx, req.GetReviewID())
	if err != nil {
		return nil, err
	}
	if review == nil {
		return &pb.GetReviewReply{Data: nil}, nil
	}
	return &pb.GetReviewReply{
		Data: &pb.ReviewInfo{
			ReviewID:     review.ReviewID,
			UserID:       review.UserID,
			OrderID:      review.OrderID,
			Score:        review.Score,
			ServiceScore: review.ServiceScore,
			ExpressScore: review.ExpressScore,
			Content:      review.Content,
			PicInfo:      review.PicInfo,
			VideoInfo:    review.VideoInfo,
			Status:       review.Status,
		},
	}, nil
}

// AuditReview O端审核评价
func (s *ReviewService) AuditReview(ctx context.Context, req *pb.AuditReviewRequest) (*pb.AuditReviewReply, error) {
	// TODO: 实现审核评价逻辑
	return &pb.AuditReviewReply{}, nil
}

// ReplyReview B端回复评价
func (s *ReviewService) ReplyReview(ctx context.Context, req *pb.ReplyReviewRequest) (*pb.ReplyReviewReply, error) {
	replyID, err := s.uc.CreateReply(ctx, &biz.ReplyParam{
		ReviewID:  req.GetReviewID(),
		StoreID:   req.GetStoreID(),
		Content:   req.GetContent(),
		PicInfo:   req.GetPicInfo(),
		VideoInfo: req.GetVideoInfo(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.ReplyReviewReply{ReplyID: replyID}, nil
}

// AppealReview B端申诉评价
func (s *ReviewService) AppealReview(ctx context.Context, req *pb.AppealReviewRequest) (*pb.AppealReviewReply, error) {
	appealID, err := s.uc.CreateAppeal(ctx, &biz.AppealParam{
		ReviewID:  req.GetReviewID(),
		StoreID:   req.GetStoreID(),
		Content:   req.GetContent(),
		Reason:    req.GetReason(),
		PicInfo:   req.GetPicInfo(),
		VideoInfo: req.GetVideoInfo(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.AppealReviewReply{AppealID: appealID}, nil
}

// AuditAppeal O端审核申诉
func (s *ReviewService) AuditAppeal(ctx context.Context, req *pb.AuditAppealRequest) (*pb.AuditAppealReply, error) {
	// TODO: 实现审核申诉逻辑
	return &pb.AuditAppealReply{}, nil
}

// ListReviewByUserID C端查看用户所有评价
func (s *ReviewService) ListReviewByUserID(ctx context.Context, req *pb.ListReviewByUserIDRequest) (*pb.ListReviewByUserIDReply, error) {
	// TODO: 实现查询用户评价列表逻辑
	return &pb.ListReviewByUserIDReply{}, nil
}

// ListReviewByStoreID 根据商家ID查询评价列表
func (s *ReviewService) ListReviewByStoreID(ctx context.Context, req *pb.ListReviewByStoreIDRequest) (*pb.ListReviewByStoreIDReply, error) {
	list, err := s.uc.ListReviewByStoreID(ctx, req.GetStoreID(), req.GetPage(), req.GetSize())
	if err != nil {
		return nil, err
	}
	var result []*pb.ReviewInfo
	for _, item := range list {
		result = append(result, &pb.ReviewInfo{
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
	return &pb.ListReviewByStoreIDReply{List: result}, nil
}
