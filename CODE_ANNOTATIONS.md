# 代码注释指南

> **说明**: 本文档标注了所有中间件功能的关键代码位置，方便你二阶段学习

---

## 📍 1. JWT 身份认证 (auth.go)

### 位置: `review-c/internal/middleware/auth.go`

```go
// ============================================
// [本次修改] 第1部分: JWT 配置
// 位置: auth.go, 第17-26行
// 说明: 配置JWT密钥、过期时间、签发者
// ============================================
var DefaultJWTConfig = &JWTConfig{
    Secret:     "review-system-secret-key-2026", // ⚠️ 生产环境应从配置中心读取
    ExpireTime: 24 * time.Hour,                    // ⏰ Token 24小时过期
    Issuer:     "review-system",
}

// ============================================
// [本次修改] 第2部分: Claims 结构体
// 位置: auth.go, 第33-38行
// 说明: 定义JWT中包含的用户信息
// ============================================
type Claims struct {
    UserID   int64  `json:"user_id"`    // 👤 用户唯一标识
    UserType string `json:"user_type"`  // 🏷️ 角色: user/business/operator
    jwt.RegisteredClaims                  // 📋 JWT标准字段(exp, iat, iss等)
}

// ============================================
// [本次修改] 第3部分: Token 生成
// 位置: auth.go, 第48-66行
// 说明: 为用户生成JWT Token
// 使用场景: 用户登录成功后生成Token返回给前端
// ============================================
func GenerateToken(userID int64, userType string) (string, error) {
    // ... 代码实现
}

// ============================================
// [本次修改] 第4部分: Token 解析
// 位置: auth.go, 第70-85行
// 说明: 验证并解析JWT Token
// 使用场景: 中间件中验证请求携带的Token
// ============================================
func ParseToken(tokenString string) (*Claims, error) {
    // ... 代码实现
}

// ============================================
// [本次修改] 第5部分: 从Header提取Token
// 位置: auth.go, 第89-102行
// 说明: 从 HTTP Authorization Header 中提取Token
// 格式: "Bearer {token}"
// ============================================
func ExtractTokenFromHeader(authHeader string) (string, error) {
    // ... 代码实现
}

// ============================================
// [本次修改] 第6部分: 上下文键定义
// 位置: auth.go, 第106-112行
// 说明: 定义存储在context中的键名
// ============================================
const (
    ContextKeyUserID   ContextKey = "user_id"    // 🔑 用户ID键
    ContextKeyUserType ContextKey = "user_type"  // 🔑 用户类型键
)
```

---

## 📍 2. HTTP 认证中间件 (http.go)

### 位置: `review-c/internal/middleware/http.go`

```go
// ============================================
// [本次修改] 第7部分: AuthMiddleware - 认证中间件
// 位置: http.go, 第18-48行
// 说明: HTTP请求认证中间件，验证JWT Token
// 使用位置: review-b, review-o 的 HTTP Server
// ============================================
func AuthMiddleware() middleware.Middleware {
    return func(handler middleware.Handler) middleware.Handler {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            // 1. 从HTTP Header提取Token
            // 2. 解析并验证Token
            // 3. 将用户信息注入context
            // 4. 调用后续handler
        }
    }
}

// ============================================
// [本次修改] 第8部分: RoleAuthMiddleware - 角色权限中间件
// 位置: http.go, 第52-79行
// 说明: 验证用户是否有权限访问该端点
// 使用位置: 
//   - review-c: 可选，部分接口使用
//   - review-b: RoleAuthMiddleware([]string{"business"})
//   - review-o: RoleAuthMiddleware([]string{"operator"})
// ============================================
func RoleAuthMiddleware(allowedRoles []string) middleware.Middleware {
    // ... 代码实现
}

// ============================================
// [本次修改] 第9部分: OptionalAuthMiddleware - 可选认证
// 位置: http.go, 第83-106行
// 说明: 验证Token（如果提供），但不强制要求
// 使用场景: C端公开接口，如查看评价详情
// ============================================
func OptionalAuthMiddleware() middleware.Middleware {
    // ... 代码实现
}
```

---

## 📍 3. 限流熔断 (ratelimit.go)

### 位置: `review-c/internal/middleware/ratelimit.go`

```go
// ============================================
// [本次修改] 第10部分: TokenBucket - 令牌桶限流器
// 位置: ratelimit.go, 第35-75行
// 说明: 实现令牌桶算法，限制请求速率
// 算法说明:
//   - 桶容量: burst (150)
//   - 产生速率: rate/秒 (100/秒)
//   - 请求消耗: 1个令牌
//   - 无令牌时: 拒绝请求
// ============================================
type TokenBucket struct {
    rate       int           // 🚀 每秒产生令牌数
    burst      int           // 🪣 桶容量（最大突发）
    tokens     int           // 🎫 当前令牌数
    lastUpdate time.Time     // ⏱️ 上次更新时间
    mu         sync.Mutex    // 🔒 互斥锁（线程安全）
}

// ============================================
// [本次修改] 第11部分: RateLimitMiddleware - 限流中间件
// 位置: ratelimit.go, 第95-108行
// 说明: HTTP限流中间件
// 使用位置: 仅 review-c (C端)
// 配置: QPS=100, Burst=150
// ============================================
func RateLimitMiddleware() middleware.Middleware {
    // ... 代码实现
}

// ============================================
// [本次修改] 第12部分: CircuitBreaker - 熔断器
// 位置: ratelimit.go, 第125-210行
// 说明: 实现熔断器模式，防止服务雪崩
// 状态流转:
//   Closed(正常) --失败5次--> Open(熔断)
//   Open(熔断) --30秒--> HalfOpen(试探)
//   HalfOpen --成功3次--> Closed(正常)
//   HalfOpen --失败1次--> Open(熔断)
// ============================================
type CircuitBreaker struct {
    config          *CircuitBreakerConfig
    state           CircuitBreakerState  // 🚦 当前状态
    failureCount    int                  // ❌ 连续失败次数
    successCount    int                  // ✅ 连续成功次数
    lastFailureTime time.Time            // ⏰ 上次失败时间
}

// ============================================
// [本次修改] 第13部分: CircuitBreakerMiddleware - 熔断中间件
// 位置: ratelimit.go, 第220-240行
// 说明: HTTP熔断中间件
// 使用位置: 仅 review-c (C端)
// ============================================
func CircuitBreakerMiddleware() middleware.Middleware {
    // ... 代码实现
}
```

---

## 📍 4. 链路追踪 (trace.go)

### 位置: `review-c/internal/middleware/trace.go`

```go
// ============================================
// [本次修改] 第14部分: TraceContext - 追踪上下文
// 位置: trace.go, 第20-28行
// 说明: 存储追踪信息的结构体
// ============================================
type TraceContext struct {
    TraceID     string    // 🆔 全局唯一追踪ID
    SpanID      string    // 📍 当前跨度ID
    ParentID    string    // 👆 父跨度ID
    StartTime   time.Time // ⏱️ 开始时间
    ServiceName string    // 🏷️ 服务名称
}

// ============================================
// [本次修改] 第15部分: TraceMiddleware - 链路追踪中间件
// 位置: trace.go, 第45-95行
// 说明: 记录请求全链路信息
// 输出示例:
//   [TRACE] [review-c] Request Start | TraceID: xxx | Method: POST | Path: /v1/review
//   [TRACE] [review-c] Request End | TraceID: xxx | Duration: 15ms | Status: SUCCESS
// ============================================
func TraceMiddleware(serviceName string) middleware.Middleware {
    // ... 代码实现
}

// ============================================
// [本次修改] 第16部分: LoggingMiddleware - 日志中间件
// 位置: trace.go, 第108-145行
// 说明: 记录详细请求日志（用于审计）
// 输出内容: 时间、方法、路径、用户ID、用户类型、耗时、状态
// ============================================
func LoggingMiddleware() middleware.Middleware {
    // ... 代码实现
}
```

---

## 📍 5. 配置中心 (config/config.go)

### 位置: `review-c/internal/config/config.go`

```go
// ============================================
// [本次修改] 第17部分: ConfigCenter - 配置中心接口
// 位置: config.go, 第20-28行
// 说明: 定义配置中心标准接口
// 实现方式: 本地文件(FileConfigCenter)
// 可扩展: Nacos、Apollo、etcd等
// ============================================
type ConfigCenter interface {
    Get(key string) (string, error)                    // 📖 获取配置
    GetJSON(key string, v interface{}) error           // 📖 获取JSON配置
    Watch(key string, callback func(string))           // 👀 监听配置变化
    Close() error                                      // 🔒 关闭连接
}

// ============================================
// [本次修改] 第18部分: FileConfigCenter - 文件配置中心
// 位置: config.go, 第32-115行
// 说明: 基于本地JSON文件的配置中心实现
// 热更新: 30秒检查一次文件变化
// ============================================
type FileConfigCenter struct {
    configPath string                    // 📁 配置文件路径
    data       map[string]interface{}    // 💾 配置数据
    watchers   map[string][]func(string) // 👀 监听器列表
}

// ============================================
// [本次修改] 第19部分: 配置加载函数
// 位置: config.go, 第180-220行
// 说明: 从配置中心加载各类配置
// 包含: JWT配置、限流配置、熔断配置
// ============================================
func LoadJWTConfig() (*JWTConfig, error)              // 🔐 加载JWT配置
func LoadRateLimitConfig() (*RateLimitConfig, error)  // 🚦 加载限流配置
func LoadCircuitBreakerConfig() (*CircuitBreakerConfig, error) // 🔥 加载熔断配置
```

---

## 📍 6. HTTP Server 配置 (server/http.go)

### 位置: `review-c/internal/server/http.go`

```go
// ============================================
// [本次修改] 第20部分: C端 HTTP Server 中间件链
// 位置: review-c/internal/server/http.go, 第28-47行
// 中间件顺序（从外到内）:
//   1. Recovery      - panic恢复（最外层）
//   2. Trace         - 链路追踪
//   3. Logging       - 请求日志
//   4. RateLimit     - 限流 ✅ C端特有
//   5. CircuitBreaker- 熔断 ✅ C端特有
//   6. Validate      - 参数校验
// ============================================
var opts = []http.ServerOption{
    http.Middleware(
        recovery.Recovery(),
        middleware.TraceMiddleware("review-c"),
        middleware.LoggingMiddleware(),
        middleware.RateLimitMiddleware(),      // ✅ C端特有
        middleware.CircuitBreakerMiddleware(), // ✅ C端特有
        validate.Validator(),
    ),
}

// ============================================
// [本次修改] 第21部分: B端 HTTP Server 中间件链
// 位置: review-b/internal/server/http.go, 第37-53行
// 中间件顺序:
//   1. Recovery      - panic恢复
//   2. Trace         - 链路追踪
//   3. Logging       - 请求日志
//   4. Auth          - JWT认证 ✅ 必须
//   5. RoleAuth      - 角色控制 ✅ 仅business
//   6. Validate      - 参数校验
// 注意: B端无限流熔断（操作频率低）
// ============================================
var opts = []http.ServerOption{
    http.Middleware(
        recovery.Recovery(),
        middleware.TraceMiddleware("review-b"),
        middleware.LoggingMiddleware(),
        middleware.AuthMiddleware(),                    // ✅ 必须认证
        middleware.RoleAuthMiddleware([]string{"business"}), // ✅ 仅商家
        validate.Validator(),
    ),
}

// ============================================
// [本次修改] 第22部分: O端 HTTP Server 中间件链
// 位置: review-o/internal/server/http.go, 第37-53行
// 中间件顺序:
//   1. Recovery      - panic恢复
//   2. Trace         - 链路追踪
//   3. Logging       - 请求日志（审计）
//   4. Auth          - JWT认证 ✅ 必须
//   5. RoleAuth      - 角色控制 ✅ 仅operator
//   6. Validate      - 参数校验
// 注意: O端最严格，需要审计日志
// ============================================
var opts = []http.ServerOption{
    http.Middleware(
        recovery.Recovery(),
        middleware.TraceMiddleware("review-o"),
        middleware.LoggingMiddleware(),                    // ✅ 审计日志
        middleware.AuthMiddleware(),                       // ✅ 必须认证
        middleware.RoleAuthMiddleware([]string{"operator"}), // ✅ 仅运营
        validate.Validator(),
    ),
}
```

---

## 📍 7. 配置文件 (configs/dynamic.json)

### 位置: `review-c/configs/dynamic.json`

```json
{
  // ============================================
  // [本次修改] 第23部分: 动态配置文件
  // 位置: configs/dynamic.json
  // 说明: 支持热更新的配置文件
  // 热更新间隔: 30秒
  // ============================================
  
  "jwt": {
    "secret": "review-system-secret-key-2026",  // 🔐 JWT密钥
    "expire_time": 24                            // ⏰ 过期时间(小时)
  },
  
  "ratelimit": {
    "qps": 100,    // 🚦 每秒请求数
    "burst": 150   // 🪣 突发请求数
  },
  
  "circuitbreaker": {
    "failure_threshold": 5,  // ❌ 失败阈值
    "success_threshold": 3,  // ✅ 成功阈值
    "timeout": 30            // ⏱️ 熔断超时(秒)
  }
}
```

---

## 🎯 学习路径建议

### 第一阶段: 理解单个功能
1. **JWT认证**: 从 `auth.go` 的 `GenerateToken` 和 `ParseToken` 开始
2. **限流**: 理解 `TokenBucket` 的 `Allow()` 方法
3. **熔断**: 理解 `CircuitBreaker` 的状态流转
4. **链路追踪**: 查看 `TraceMiddleware` 的日志输出
5. **配置中心**: 修改 `dynamic.json` 观察热更新

### 第二阶段: 理解中间件链
1. 查看 `server/http.go` 中的中间件顺序
2. 理解为什么是这个顺序（洋葱模型）
3. 对比 C/B/O 三端的差异

### 第三阶段: 实践调试
1. 在关键位置添加 `fmt.Printf` 打印调试信息
2. 使用 curl 测试各种场景
3. 观察日志输出

---

## 🔍 关键代码行号速查

| 功能 | 文件 | 行号范围 |
|------|------|----------|
| JWT配置 | auth.go | 17-26 |
| Claims结构体 | auth.go | 33-38 |
| Token生成 | auth.go | 48-66 |
| Token解析 | auth.go | 70-85 |
| Auth中间件 | http.go | 18-48 |
| RoleAuth中间件 | http.go | 52-79 |
| TokenBucket | ratelimit.go | 35-75 |
| 限流中间件 | ratelimit.go | 95-108 |
| 熔断器 | ratelimit.go | 125-210 |
| 熔断中间件 | ratelimit.go | 220-240 |
| Trace中间件 | trace.go | 45-95 |
| Logging中间件 | trace.go | 108-145 |
| 配置中心接口 | config.go | 20-28 |
| 文件配置中心 | config.go | 32-115 |
| C端Server | review-c/server/http.go | 28-47 |
| B端Server | review-b/server/http.go | 37-53 |
| O端Server | review-o/server/http.go | 37-53 |

---

## 💡 调试技巧

在每个中间件的关键位置添加日志：

```go
func SomeMiddleware() middleware.Middleware {
    return func(handler middleware.Handler) middleware.Handler {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            // 🔴 添加这里: 进入中间件
            fmt.Printf("[DEBUG] Enter middleware: %s\n", "SomeMiddleware")
            
            resp, err := handler(ctx, req)
            
            // 🔴 添加这里: 离开中间件
            fmt.Printf("[DEBUG] Leave middleware: %s, err: %v\n", "SomeMiddleware", err)
            return resp, err
        }
    }
}
```

这样可以看到中间件的执行顺序和耗时。
