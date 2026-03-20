package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/uuid"
)

// ============================================
// [本次修改] 分布式链路追踪中间件
// 功能：记录请求链路，便于排查问题和性能分析
// 适用端：C端(用户)、B端(商家)、O端(运营)
// 修改时间：2026-03-08
// ============================================

// TraceContext 追踪上下文
// [本次修改] 定义追踪信息结构体
type TraceContext struct {
	TraceID    string    // 全局唯一追踪ID
	SpanID     string    // 当前跨度ID
	ParentID   string    // 父跨度ID
	StartTime  time.Time // 开始时间
	ServiceName string   // 服务名称
}

// ContextKeyTrace 追踪上下文键
// [本次修改] 定义上下文键
const ContextKeyTrace = "trace_context"

// GenerateTraceID 生成追踪ID
// [本次修改] 使用UUID生成唯一追踪ID
func GenerateTraceID() string {
	return uuid.New().String()
}

// GenerateSpanID 生成跨度ID
// [本次修改] 生成短格式的跨度ID
func GenerateSpanID() string {
	// 使用UUID前8位作为跨度ID
	return uuid.New().String()[:8]
}

// TraceMiddleware 链路追踪中间件
// [本次修改] 创建链路追踪中间件
// 功能：
//   1. 生成/提取 TraceID
//   2. 记录请求开始和结束时间
//   3. 记录请求路径、方法、状态码
//   4. 将追踪信息注入上下文，传递给下游服务
// 使用场景：所有HTTP接口的入口
func TraceMiddleware(serviceName string) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			startTime := time.Now()

			// 创建追踪上下文
			traceCtx := &TraceContext{
				TraceID:     GenerateTraceID(),
				SpanID:      GenerateSpanID(),
				StartTime:   startTime,
				ServiceName: serviceName,
			}

			// 尝试从HTTP Header中提取上游传递的TraceID
			if ht, ok := http.RequestFromServerContext(ctx); ok {
				if parentTraceID := ht.Header.Get("X-Trace-ID"); parentTraceID != "" {
					traceCtx.TraceID = parentTraceID
					traceCtx.ParentID = ht.Header.Get("X-Span-ID")
				}

				// 打印请求开始日志
				fmt.Printf("[TRACE] [%s] Request Start | TraceID: %s | SpanID: %s | Method: %s | Path: %s | Time: %s\n",
					serviceName,
					traceCtx.TraceID,
					traceCtx.SpanID,
					ht.Method,
					ht.URL.Path,
					startTime.Format("2006-01-02 15:04:05.000"),
				)
			}

			// 将追踪上下文注入到context
			ctx = context.WithValue(ctx, ContextKeyTrace, traceCtx)

			// 执行实际请求
			resp, err := handler(ctx, req)

			// 计算耗时
			duration := time.Since(startTime)

			// 打印请求结束日志
			status := "SUCCESS"
			if err != nil {
				status = fmt.Sprintf("ERROR: %v", err)
			}
			fmt.Printf("[TRACE] [%s] Request End | TraceID: %s | SpanID: %s | Duration: %v | Status: %s\n",
				serviceName,
				traceCtx.TraceID,
				traceCtx.SpanID,
				duration,
				status,
			)

			return resp, err
		}
	}
}

// GetTraceContext 从上下文中获取追踪信息
// [本次修改] 添加上下文工具函数
func GetTraceContext(ctx context.Context) (*TraceContext, bool) {
	traceCtx, ok := ctx.Value(ContextKeyTrace).(*TraceContext)
	return traceCtx, ok
}

// GetTraceHeaders 获取追踪相关的HTTP Header
// [本次修改] 用于向下游服务传递追踪信息
func GetTraceHeaders(ctx context.Context) map[string]string {
	headers := make(map[string]string)
	if traceCtx, ok := GetTraceContext(ctx); ok {
		headers["X-Trace-ID"] = traceCtx.TraceID
		headers["X-Span-ID"] = traceCtx.SpanID
		headers["X-Parent-ID"] = traceCtx.ParentID
	}
	return headers
}

// LoggingMiddleware 日志中间件
// [本次修改] 创建详细的请求日志中间件
// 功能：记录请求和响应的详细信息，便于调试
func LoggingMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			startTime := time.Now()

			// 获取请求信息
			var method, path string
			if ht, ok := http.RequestFromServerContext(ctx); ok {
				method = ht.Method
				path = ht.URL.Path
			}

			// 获取用户信息（如果已认证）
			userID, _ := GetUserIDFromContext(ctx)
			userType, _ := GetUserTypeFromContext(ctx)

			// 打印请求日志
			fmt.Printf("[LOG] Request | Time: %s | Method: %s | Path: %s | UserID: %d | UserType: %s\n",
				startTime.Format("2006-01-02 15:04:05"),
				method,
				path,
				userID,
				userType,
			)

			// 执行请求
			resp, err := handler(ctx, req)

			// 打印响应日志
			duration := time.Since(startTime)
			if err != nil {
				fmt.Printf("[LOG] Response | Duration: %v | Error: %v\n", duration, err)
			} else {
				fmt.Printf("[LOG] Response | Duration: %v | Success\n", duration)
			}

			return resp, err
		}
	}
}
