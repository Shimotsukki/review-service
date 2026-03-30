package server

import (
	"errors"
	"fmt"
	"review-c/internal/conf"
	"review-c/internal/middleware"
	"review-c/internal/service"
	reviewv1 "review-service/api/review/v1"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer new an HTTP server.
// [本次修改] 添加完整的中间件链
// C端中间件配置：
//  1. Recovery - panic恢复
//  2. Trace - 链路追踪
//  3. Logging - 请求日志
//  4. RateLimit - 限流（C端专用）
//  5. CircuitBreaker - 熔断（C端专用）
//  6. OptionalAuth - 主链路解析JWT，公开接口可匿名访问
//  7. Validate - 参数校验
//
// 修改时间：2026-03-08
func NewHTTPServer(c *conf.Server, review *service.ReviewService, logger log.Logger) *http.Server {
	// ============================================
	// [本次修改] C端中间件链配置
	// ============================================
	var opts = []http.ServerOption{
		http.Middleware(
			// 1. Recovery - 最外层，捕获所有panic
			recovery.Recovery(),
			// 2. Trace - 链路追踪，记录请求全链路
			middleware.TraceMiddleware("review-c"),
			// 3. Logging - 请求日志，记录详细信息
			middleware.LoggingMiddleware(),
			// 4. RateLimit - 限流保护（C端专用）
			middleware.RateLimitMiddleware(),
			// 5. CircuitBreaker - 熔断保护（C端专用）
			middleware.CircuitBreakerMiddleware(),
			// 6. JWT 解析进入主链路，私有接口在handler内强制要求已登录且为user角色
			middleware.OptionalAuthMiddleware(),
			// 7. Validate - 参数校验
			validate.Validator(),
		),
	}

	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}

	srv := http.NewServer(opts...)
	registerReviewRoutes(srv, review)

	return srv
}

func registerReviewRoutes(srv *http.Server, review *service.ReviewService) {
	r := srv.Route("/")

	r.POST("/v1/review", func(ctx http.Context) error {
		authUserID, err := requireUserAuth(ctx)
		if err != nil {
			return err
		}

		var in reviewv1.CreateReviewRequest
		if err := ctx.Bind(&in); err != nil {
			return err
		}
		if err := ctx.BindQuery(&in); err != nil {
			return err
		}
		in.UserID = authUserID
		if err := in.Validate(); err != nil {
			return err
		}
		data, err := review.CreateReview(ctx, &in)
		if err != nil {
			return err
		}
		return ctx.Result(200, data)
	})

	r.GET("/v1/review/{reviewID}", func(ctx http.Context) error {
		type uri struct {
			ReviewID string `json:"reviewID"`
		}
		var in uri
		if err := ctx.BindVars(&in); err != nil {
			return err
		}
		reviewID, err := strconv.ParseInt(in.ReviewID, 10, 64)
		if err != nil {
			return err
		}
		req := &reviewv1.GetReviewRequest{ReviewID: reviewID}
		if err := req.Validate(); err != nil {
			return err
		}
		data, err := review.GetReview(ctx, req)
		if err != nil {
			return err
		}
		return ctx.Result(200, data)
	})

	r.GET("/v1/{userID}/reviews", func(ctx http.Context) error {
		authUserID, err := requireUserAuth(ctx)
		if err != nil {
			return err
		}

		type uri struct {
			UserID string `json:"userID"`
		}
		type query struct {
			Page int32 `json:"page"`
			Size int32 `json:"size"`
		}
		var inURI uri
		if err := ctx.BindVars(&inURI); err != nil {
			return err
		}
		var inQuery query
		if err := ctx.BindQuery(&inQuery); err != nil {
			return err
		}
		userID, err := strconv.ParseInt(inURI.UserID, 10, 64)
		if err != nil {
			return err
		}
		if userID != authUserID {
			return fmt.Errorf("forbidden: cannot access other user's reviews")
		}
		if inQuery.Page <= 0 {
			inQuery.Page = 1
		}
		if inQuery.Size <= 0 {
			inQuery.Size = 10
		}
		req := &reviewv1.ListReviewByUserIDRequest{
			UserID: userID,
			Page:   inQuery.Page,
			Size:   inQuery.Size,
		}
		if err := req.Validate(); err != nil {
			return err
		}
		data, err := review.ListReviewByUserID(ctx, req)
		if err != nil {
			return err
		}
		return ctx.Result(200, data)
	})

	r.GET("/v1/store/{storeID}/reviews", func(ctx http.Context) error {
		type uri struct {
			StoreID string `json:"storeID"`
		}
		type query struct {
			Page int32 `json:"page"`
			Size int32 `json:"size"`
		}
		var inURI uri
		if err := ctx.BindVars(&inURI); err != nil {
			return err
		}
		var inQuery query
		if err := ctx.BindQuery(&inQuery); err != nil {
			return err
		}
		storeID, err := strconv.ParseInt(inURI.StoreID, 10, 64)
		if err != nil {
			return err
		}
		if inQuery.Page <= 0 {
			inQuery.Page = 1
		}
		if inQuery.Size <= 0 {
			inQuery.Size = 10
		}
		req := &reviewv1.ListReviewByStoreIDRequest{
			StoreID: storeID,
			Page:    inQuery.Page,
			Size:    inQuery.Size,
		}
		if req.StoreID <= 0 {
			return errors.New("storeID must be greater than 0")
		}
		data, err := review.ListReviewByStoreID(ctx, req)
		if err != nil {
			return err
		}
		return ctx.Result(200, data)
	})
}

func requireUserAuth(ctx http.Context) (int64, error) {
	userID, ok := middleware.GetUserIDFromContext(ctx)
	if !ok {
		return 0, errors.New("unauthorized: login required")
	}

	userType, ok := middleware.GetUserTypeFromContext(ctx)
	if !ok {
		return 0, errors.New("unauthorized: user type missing")
	}
	if userType != "user" {
		return 0, fmt.Errorf("forbidden: user type '%s' is not allowed", userType)
	}

	return userID, nil
}
