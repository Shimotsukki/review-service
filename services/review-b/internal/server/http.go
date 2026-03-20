package server

import (
	businessv1 "review-b/api/business/v1"
	"review-b/internal/conf"
	"review-b/internal/middleware"
	"review-b/internal/service"
	reviewv1 "review-service/api/review/v1"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer new an HTTP server.
// [本次修改] 添加完整的中间件链
// B端中间件配置：
//  1. Recovery - panic恢复
//  2. Trace - 链路追踪
//  3. Logging - 请求日志
//  4. Auth - JWT认证（B端必须认证）
//  5. RoleAuth - 角色权限控制（仅允许business角色）
//  6. Validate - 参数校验
//
// 注意：B端没有限流熔断，因为商家操作频率较低，但需要严格权限控制
// 修改时间：2026-03-08
func NewHTTPServer(c *conf.Server, business *service.BusinessService, review *service.ReviewService, logger log.Logger) *http.Server {
	// ============================================
	// [本次修改] B端中间件链配置
	// B端特点：
	//   - 必须登录认证
	//   - 严格角色控制（仅商家）
	//   - 不需要限流（操作频率低）
	//   - 不需要熔断（内部调用）
	// ============================================
	var opts = []http.ServerOption{
		http.Middleware(
			// 1. Recovery - 最外层，捕获所有panic
			recovery.Recovery(),
			// 2. Trace - 链路追踪，记录请求全链路
			middleware.TraceMiddleware("review-b"),
			// 3. Logging - 请求日志，记录详细信息
			middleware.LoggingMiddleware(),
			// 4. Auth - JWT认证（B端必须认证）
			middleware.AuthMiddleware(),
			// 5. RoleAuth - 角色权限控制（仅允许business角色）
			// [本次修改] B端权限控制：只允许商家角色访问
			middleware.RoleAuthMiddleware([]string{"business"}),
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

	// 注册商家端API
	businessv1.RegisterBusinessHTTPServer(srv, business)
	reviewv1.RegisterReviewHTTPServer(srv, review)

	// [本次修改] 添加自定义路由
	r := srv.Route("/")

	// 商家查询评价列表接口
	r.GET("b/v1/store/{storeID}/reviews", func(ctx http.Context) error {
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
		list, err := business.ListReviewByStoreID(ctx, storeID, inQuery.Page, inQuery.Size)
		if err != nil {
			return err
		}
		return ctx.Result(200, map[string]interface{}{
			"storeID": storeID,
			"page":    inQuery.Page,
			"size":    inQuery.Size,
			"list":    list,
		})
	})

	return srv
}
