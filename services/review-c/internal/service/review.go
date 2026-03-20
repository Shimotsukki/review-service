package service

import (
	"context"
	"review-c/internal/biz"

	pb "review-service/api/review/v1"
)

// ReviewService 评价服务
type ReviewService struct {
	pb.UnimplementedReviewServer

	uc *biz.ReviewUsecase
}

// NewReviewService 创建评价服务
func NewReviewService(uc *biz.ReviewUsecase) *ReviewService {
	return &ReviewService{uc: uc}
}

// CreateReview 创建评价
func (s *ReviewService) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.CreateReviewReply, error) {
	reviewID, err := s.uc.CreateReview(ctx, &biz.CreateReviewParam{
		UserID:       req.GetUserID(),
		OrderID:      req.GetOrderID(),
		StoreID:      req.GetStoreID(),
		Score:        req.GetScore(),
		ServiceScore: req.GetServiceScore(),
		ExpressScore: req.GetExpressScore(),
		Content:      req.GetContent(),
		PicInfo:      req.GetPicInfo(),
		VideoInfo:    req.GetVideoInfo(),
		Anonymous:    req.GetAnonymous(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateReviewReply{ReviewID: reviewID}, nil
}

// GetReview 获取评价详情
func (s *ReviewService) GetReview(ctx context.Context, req *pb.GetReviewRequest) (*pb.GetReviewReply, error) {
	review, err := s.uc.GetReview(ctx, req.GetReviewID())
	if err != nil {
		return nil, err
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

// ListReviewByUserID 查询用户评价列表
func (s *ReviewService) ListReviewByUserID(ctx context.Context, req *pb.ListReviewByUserIDRequest) (*pb.ListReviewByUserIDReply, error) {
	reviews, err := s.uc.ListReviewByUserID(ctx, req.GetUserID(), req.GetPage(), req.GetSize())
	if err != nil {
		return nil, err
	}
	list := make([]*pb.ReviewInfo, 0, len(reviews))
	for _, r := range reviews {
		list = append(list, &pb.ReviewInfo{
			ReviewID:     r.ReviewID,
			UserID:       r.UserID,
			OrderID:      r.OrderID,
			Score:        r.Score,
			ServiceScore: r.ServiceScore,
			ExpressScore: r.ExpressScore,
			Content:      r.Content,
			PicInfo:      r.PicInfo,
			VideoInfo:    r.VideoInfo,
			Status:       r.Status,
		})
	}
	return &pb.ListReviewByUserIDReply{List: list}, nil
}

// ListReviewByStoreID 查询店铺评价列表（C端公开能力）
func (s *ReviewService) ListReviewByStoreID(ctx context.Context, req *pb.ListReviewByStoreIDRequest) (*pb.ListReviewByStoreIDReply, error) {
	reviews, err := s.uc.ListReviewByStoreID(ctx, req.GetStoreID(), req.GetPage(), req.GetSize())
	if err != nil {
		return nil, err
	}
	list := make([]*pb.ReviewInfo, 0, len(reviews))
	for _, r := range reviews {
		list = append(list, &pb.ReviewInfo{
			ReviewID:     r.ReviewID,
			UserID:       r.UserID,
			OrderID:      r.OrderID,
			Score:        r.Score,
			ServiceScore: r.ServiceScore,
			ExpressScore: r.ExpressScore,
			Content:      r.Content,
			PicInfo:      r.PicInfo,
			VideoInfo:    r.VideoInfo,
			Status:       r.Status,
		})
	}
	return &pb.ListReviewByStoreIDReply{List: list}, nil
}
