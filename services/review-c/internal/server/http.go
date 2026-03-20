package server

import (
	"review-c/internal/conf"
	"review-c/internal/middleware"
	"review-c/internal/service"
	reviewv1 "review-service/api/review/v1"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
	kratosMiddleware "github.com/go-kratos/kratos/v2/middleware"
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
//  6. Auth - JWT认证（部分接口可选）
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
			// 6. Validate - 参数校验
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

	// 注册C端API
	reviewv1.RegisterReviewHTTPServer(srv, review)

	// [本次修改] 添加自定义路由，使用可选认证
	r := srv.Route("/")

	// 公开接口 - 不需要认证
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
		// [本次修改] 使用正确的请求参数调用GetReview
		data, err := review.GetReview(ctx, &reviewv1.GetReviewRequest{ReviewID: reviewID})
		if err != nil {
			return err
		}
		return ctx.Result(200, data)
	})

	// C端查看店铺评价列表（公开）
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
		data, err := review.ListReviewByStoreID(ctx, &reviewv1.ListReviewByStoreIDRequest{
			StoreID: storeID,
			Page:    inQuery.Page,
			Size:    inQuery.Size,
		})
		if err != nil {
			return err
		}
		return ctx.Result(200, data)
	})

	return srv
}

// NewAuthenticatedHTTPServer 创建需要认证的HTTP服务器
// [本次修改] 创建带认证的HTTP服务器
// 用于需要登录的接口
func NewAuthenticatedHTTPServer(c *conf.Server, review *service.ReviewService, logger log.Logger) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			middleware.TraceMiddleware("review-c"),
			middleware.LoggingMiddleware(),
			middleware.RateLimitMiddleware(),
			middleware.CircuitBreakerMiddleware(),
			// [本次修改] 添加JWT认证和角色验证（仅允许user角色）
			middleware.AuthMiddleware(),
			middleware.RoleAuthMiddleware([]string{"user"}),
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
	reviewv1.RegisterReviewHTTPServer(srv, review)

	return srv
}

// ChainMiddleware 链式组合中间件
// [本次修改] 辅助函数，用于组合多个中间件
func ChainMiddleware(mws ...kratosMiddleware.Middleware) kratosMiddleware.Middleware {
	return func(handler kratosMiddleware.Handler) kratosMiddleware.Handler {
		for i := len(mws) - 1; i >= 0; i-- {
			handler = mws[i](handler)
		}
		return handler
	}
}
