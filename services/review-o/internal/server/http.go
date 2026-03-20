package server

import (
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"

	v1 "review-o/api/operation/v1"
	"review-o/internal/conf"
	"review-o/internal/middleware"
	"review-o/internal/service"
)

// NewHTTPServer new an HTTP server with middleware.
// [本次修改] 添加完整的中间件链
// O端中间件配置：
//  1. Recovery - panic恢复
//  2. Trace - 链路追踪
//  3. Logging - 请求日志
//  4. Auth - JWT认证（O端必须认证）
//  5. RoleAuth - 角色权限控制（仅允许operator角色）
//  6. Validate - 参数校验
//
// 注意：O端没有限流熔断，因为运营操作频率低且重要，但需要最严格的权限控制
// 修改时间：2026-03-08
func NewHTTPServer(c *conf.Server, o *service.OperationService, logger log.Logger) *http.Server {
	// ============================================
	// [本次修改] O端中间件链配置
	// O端特点：
	//   - 必须登录认证
	//   - 最严格的角色控制（仅运营人员）
	//   - 不需要限流（操作频率极低）
	//   - 不需要熔断（内部调用）
	// ============================================
	var opts = []http.ServerOption{
		http.Middleware(
			// 1. Recovery - 最外层，捕获所有panic
			recovery.Recovery(),
			// 2. Trace - 链路追踪，记录请求全链路
			middleware.TraceMiddleware("review-o"),
			// 3. Logging - 请求日志，记录详细信息（O端操作需要审计）
			middleware.LoggingMiddleware(),
			// 4. Auth - JWT认证（O端必须认证）
			middleware.AuthMiddleware(),
			// 5. RoleAuth - 角色权限控制（仅允许operator角色）
			// [本次修改] O端权限控制：只允许运营角色访问，最严格的控制
			middleware.RoleAuthMiddleware([]string{"operator"}),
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
	v1.RegisterOperationHTTPServer(srv, o)

	// [本次修改] 添加自定义路由
	r := srv.Route("/")

	// O端查询评价详情接口（带认证）
	r.GET("o/v1/review/{reviewID}", func(ctx http.Context) error {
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
		data, err := o.GetReview(ctx, reviewID)
		if err != nil {
			return err
		}
		return ctx.Result(200, data)
	})

	// O端查询待审核评价列表（带认证）
	r.GET("o/v1/reviews/pending", func(ctx http.Context) error {
		type query struct {
			Page int32 `json:"page"`
			Size int32 `json:"size"`
		}
		var inQuery query
		if err := ctx.BindQuery(&inQuery); err != nil {
			return err
		}
		if inQuery.Page <= 0 {
			inQuery.Page = 1
		}
		if inQuery.Size <= 0 {
			inQuery.Size = 10
		}
		list, err := o.ListPendingReviews(ctx, inQuery.Page, inQuery.Size)
		if err != nil {
			return err
		}
		return ctx.Result(200, map[string]interface{}{
			"page": inQuery.Page,
			"size": inQuery.Size,
			"list": list,
		})
	})

	return srv
}
