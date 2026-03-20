package middleware

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
)

// ============================================
// [本次修改] 限流熔断中间件（C端专用）
// 功能：保护C端接口，防止流量过大导致服务崩溃
// 适用端：C端(用户)
// 修改时间：2026-03-08
// ============================================

// RateLimiterConfig 限流配置
// [本次修改] 添加限流配置结构体
type RateLimiterConfig struct {
	// QPS 每秒允许的请求数
	QPS int
	// Burst 突发流量限制
	Burst int
}

// DefaultRateLimiterConfig 默认限流配置
// [本次修改] 提供默认配置
var DefaultRateLimiterConfig = &RateLimiterConfig{
	QPS:   100, // 每秒100个请求
	Burst: 150, // 突发150个请求
}

// TokenBucket 令牌桶限流器
// [本次修改] 实现令牌桶算法
type TokenBucket struct {
	rate       int           // 每秒产生令牌数
	burst      int           // 桶容量
	tokens     int           // 当前令牌数
	lastUpdate time.Time     // 上次更新时间
	mu         sync.Mutex    // 互斥锁
}

// NewTokenBucket 创建令牌桶
// [本次修改] 令牌桶构造函数
func NewTokenBucket(rate, burst int) *TokenBucket {
	return &TokenBucket{
		rate:       rate,
		burst:      burst,
		tokens:     burst,
		lastUpdate: time.Now(),
	}
}

// Allow 判断是否允许请求
// [本次修改] 令牌桶核心算法
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	// 计算自上次更新以来产生的令牌数
	elapsed := now.Sub(tb.lastUpdate).Seconds()
	tb.tokens += int(elapsed * float64(tb.rate))
	if tb.tokens > tb.burst {
		tb.tokens = tb.burst
	}
	tb.lastUpdate = now

	// 判断是否有可用令牌
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

// GlobalRateLimiter 全局限流器实例
// [本次修改] 创建全局限流器
var GlobalRateLimiter = NewTokenBucket(
	DefaultRateLimiterConfig.QPS,
	DefaultRateLimiterConfig.Burst,
)

// RateLimitMiddleware 限流中间件
// [本次修改] 创建限流中间件
// 功能：基于令牌桶算法限制请求速率
// 使用场景：C端高频接口，如创建评价、查询列表等
func RateLimitMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			if !GlobalRateLimiter.Allow() {
				return nil, fmt.Errorf("rate limit exceeded: too many requests")
			}
			return handler(ctx, req)
		}
	}
}

// CircuitBreakerState 熔断器状态
// [本次修改] 定义熔断器状态枚举
type CircuitBreakerState int

const (
	StateClosed    CircuitBreakerState = iota // 关闭状态：正常通过
	StateOpen                                 // 开启状态：拒绝请求
	StateHalfOpen                             // 半开状态：试探性放行
)

// CircuitBreakerConfig 熔断器配置
// [本次修改] 添加熔断器配置结构体
type CircuitBreakerConfig struct {
	FailureThreshold int           // 失败阈值，达到后熔断
	SuccessThreshold int           // 成功阈值，半开状态下达到后关闭
	Timeout          time.Duration // 熔断超时时间
}

// DefaultCircuitBreakerConfig 默认熔断配置
// [本次修改] 提供默认配置
var DefaultCircuitBreakerConfig = &CircuitBreakerConfig{
	FailureThreshold: 5,                // 5次失败触发熔断
	SuccessThreshold: 3,                // 3次成功恢复服务
	Timeout:          30 * time.Second, // 熔断30秒后进入半开状态
}

// CircuitBreaker 熔断器
// [本次修改] 实现熔断器模式
type CircuitBreaker struct {
	config         *CircuitBreakerConfig
	state          CircuitBreakerState
	failureCount   int
	successCount   int
	lastFailureTime time.Time
	mu             sync.RWMutex
}

// NewCircuitBreaker 创建熔断器
// [本次修改] 熔断器构造函数
func NewCircuitBreaker(config *CircuitBreakerConfig) *CircuitBreaker {
	if config == nil {
		config = DefaultCircuitBreakerConfig
	}
	return &CircuitBreaker{
		config: config,
		state:  StateClosed,
	}
}

// Allow 判断是否允许请求
// [本次修改] 熔断器核心逻辑
func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		// 检查是否超过超时时间
		if time.Since(cb.lastFailureTime) > cb.config.Timeout {
			cb.state = StateHalfOpen
			cb.failureCount = 0
			cb.successCount = 0
			return true
		}
		return false
	case StateHalfOpen:
		return true
	}
	return false
}

// RecordSuccess 记录成功
// [本次修改] 记录请求成功
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateHalfOpen:
		cb.successCount++
		if cb.successCount >= cb.config.SuccessThreshold {
			cb.state = StateClosed
			cb.failureCount = 0
			cb.successCount = 0
		}
	case StateClosed:
		cb.failureCount = 0
	}
}

// RecordFailure 记录失败
// [本次修改] 记录请求失败
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailureTime = time.Now()

	switch cb.state {
	case StateHalfOpen:
		cb.state = StateOpen
	case StateClosed:
		if cb.failureCount >= cb.config.FailureThreshold {
			cb.state = StateOpen
		}
	}
}

// GlobalCircuitBreaker 全局熔断器实例
// [本次修改] 创建全局熔断器
var GlobalCircuitBreaker = NewCircuitBreaker(DefaultCircuitBreakerConfig)

// CircuitBreakerMiddleware 熔断中间件
// [本次修改] 创建熔断中间件
// 功能：在服务故障时快速失败，防止雪崩效应
// 使用场景：C端调用核心服务的接口
func CircuitBreakerMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			if !GlobalCircuitBreaker.Allow() {
				return nil, fmt.Errorf("circuit breaker is open: service temporarily unavailable")
			}

			resp, err := handler(ctx, req)
			if err != nil {
				GlobalCircuitBreaker.RecordFailure()
				return nil, err
			}

			GlobalCircuitBreaker.RecordSuccess()
			return resp, nil
		}
	}
}
