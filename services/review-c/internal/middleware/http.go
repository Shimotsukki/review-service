package middleware

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// ============================================
// [本次修改] HTTP 中间件包装器
// 功能：将 Kratos HTTP 中间件与自定义认证逻辑结合
// 适用端：C端(用户)、B端(商家)、O端(运营)
// 修改时间：2026-03-08
// ============================================

// AuthMiddleware HTTP认证中间件
// [本次修改] 创建HTTP认证中间件，验证JWT Token
// 功能：
//   1. 从HTTP Header中提取Authorization
//   2. 解析并验证JWT Token
//   3. 将用户信息注入上下文
// 使用方式：在HTTP Server初始化时添加
func AuthMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 从HTTP上下文中获取请求信息
			if ht, ok := http.RequestFromServerContext(ctx); ok {
				// 从Header中提取Token
				authHeader := ht.Header.Get("Authorization")
				tokenString, err := ExtractTokenFromHeader(authHeader)
				if err != nil {
					return nil, fmt.Errorf("unauthorized: %v", err)
				}

				// 解析Token
				claims, err := ParseToken(tokenString)
				if err != nil {
					return nil, fmt.Errorf("unauthorized: invalid token")
				}

				// 将用户信息注入上下文
				ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
				ctx = context.WithValue(ctx, ContextKeyUserType, claims.UserType)
			}

			return handler(ctx, req)
		}
	}
}

// RoleAuthMiddleware 角色权限验证中间件
// [本次修改] 创建角色权限验证中间件
// 功能：验证用户是否有权限访问该端点
// 参数：
//   - allowedRoles: 允许访问的角色列表，如 ["user"], ["business"], ["operator"]
// 使用场景：
//   - C端接口：只允许 "user"
//   - B端接口：只允许 "business"
//   - O端接口：只允许 "operator"
func RoleAuthMiddleware(allowedRoles []string) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 从上下文中获取用户类型
			userType, ok := GetUserTypeFromContext(ctx)
			if !ok {
				return nil, fmt.Errorf("unauthorized: user type not found in context")
			}

			// 验证用户角色是否在允许列表中
			allowed := false
			for _, role := range allowedRoles {
				if userType == role {
					allowed = true
					break
				}
			}

			if !allowed {
				return nil, fmt.Errorf("forbidden: user type '%s' is not allowed", userType)
			}

			return handler(ctx, req)
		}
	}
}

// OptionalAuthMiddleware 可选认证中间件
// [本次修改] 创建可选认证中间件
// 功能：验证Token（如果提供），但不强制要求
// 使用场景：部分接口需要登录但不是必须的，如浏览公开内容
func OptionalAuthMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			if ht, ok := http.RequestFromServerContext(ctx); ok {
				authHeader := ht.Header.Get("Authorization")
				if authHeader != "" {
					tokenString, err := ExtractTokenFromHeader(authHeader)
					if err == nil {
						claims, err := ParseToken(tokenString)
						if err == nil {
							// 将用户信息注入上下文（可选）
							ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
							ctx = context.WithValue(ctx, ContextKeyUserType, claims.UserType)
						}
					}
				}
			}

			return handler(ctx, req)
		}
	}
}
