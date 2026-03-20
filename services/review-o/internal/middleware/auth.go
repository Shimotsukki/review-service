package middleware

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ============================================
// [本次修改] JWT 身份认证中间件
// 功能：验证用户身份，解析 JWT Token
// 适用端：C端(用户)、B端(商家)、O端(运营)
// 修改时间：2026-03-08
// ============================================

// JWTConfig JWT配置
// [本次修改] 添加 JWT 配置结构体
type JWTConfig struct {
	Secret     string        // JWT密钥
	ExpireTime time.Duration // 过期时间
	Issuer     string        // 签发者
}

// DefaultJWTConfig 默认JWT配置
// [本次修改] 提供默认配置
var DefaultJWTConfig = &JWTConfig{
	Secret:     "review-system-secret-key-2026", // 生产环境应从配置中心读取
	ExpireTime: 24 * time.Hour,                    // 24小时过期
	Issuer:     "review-system",
}

// Claims JWT声明结构
// [本次修改] 定义 JWT Claims 结构
type Claims struct {
	UserID   int64  `json:"user_id"`
	UserType string `json:"user_type"` // user: C端用户, business: B端商家, operator: O端运营
	jwt.RegisteredClaims
}

// GenerateToken 生成JWT Token
// [本次修改] 添加 Token 生成函数
// 参数：
//   - userID: 用户ID
//   - userType: 用户类型 (user/business/operator)
// 返回：
//   - token字符串
//   - 错误信息
func GenerateToken(userID int64, userType string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		UserType: userType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(DefaultJWTConfig.ExpireTime)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    DefaultJWTConfig.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(DefaultJWTConfig.Secret))
}

// ParseToken 解析JWT Token
// [本次修改] 添加 Token 解析函数
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(DefaultJWTConfig.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}

// ExtractTokenFromHeader 从HTTP Header中提取Token
// [本次修改] 添加 Token 提取函数
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is empty")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if !(len(parts) == 2 && strings.ToLower(parts[0]) == "bearer") {
		return "", fmt.Errorf("authorization header format must be Bearer {token}")
	}

	return parts[1], nil
}

// ContextKey 上下文键类型，避免冲突
// [本次修改] 添加上下文键
type ContextKey string

const (
	// ContextKeyUserID 用户ID上下文键
	ContextKeyUserID ContextKey = "user_id"
	// ContextKeyUserType 用户类型上下文键
	ContextKeyUserType ContextKey = "user_type"
)

// GetUserIDFromContext 从上下文中获取用户ID
// [本次修改] 添加上下文工具函数
func GetUserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(ContextKeyUserID).(int64)
	return userID, ok
}

// GetUserTypeFromContext 从上下文中获取用户类型
// [本次修改] 添加上下文工具函数
func GetUserTypeFromContext(ctx context.Context) (string, bool) {
	userType, ok := ctx.Value(ContextKeyUserType).(string)
	return userType, ok
}
