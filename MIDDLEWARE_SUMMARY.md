# 中间件功能添加总结

> **修改时间**: 2026-03-08  
> **修改内容**: 为 C端、B端、O端添加完整的中间件链  
> **目标**: 学习微服务架构中的认证、限流、熔断、链路追踪和配置中心

---

## 📋 添加的功能清单

### 1. ✅ JWT 身份认证 (所有端)

**文件位置**:
- `review-c/internal/middleware/auth.go`
- `review-b/internal/middleware/auth.go`
- `review-o/internal/middleware/auth.go`

**功能说明**:
- 生成和解析 JWT Token
- 从 HTTP Header 中提取 Token
- 支持用户类型: `user`(C端)、`business`(B端)、`operator`(O端)
- Token 过期时间: 24小时

**关键函数**:
```go
// 生成Token
func GenerateToken(userID int64, userType string) (string, error)

// 解析Token
func ParseToken(tokenString string) (*Claims, error)

// 从Context获取用户信息
func GetUserIDFromContext(ctx context.Context) (int64, bool)
func GetUserTypeFromContext(ctx context.Context) (string, bool)
```

---

### 2. ✅ 限流熔断 (仅C端)

**文件位置**:
- `review-c/internal/middleware/ratelimit.go`

**功能说明**:

#### 限流 (Token Bucket算法)
- QPS: 100 (每秒100个请求)
- Burst: 150 (突发150个请求)

#### 熔断 (Circuit Breaker)
- 失败阈值: 5次 (触发熔断)
- 成功阈值: 3次 (恢复服务)
- 熔断超时: 30秒
- 状态: Closed(正常) → Open(熔断) → HalfOpen(试探)

**关键函数**:
```go
// 限流中间件
func RateLimitMiddleware() middleware.Middleware

// 熔断中间件
func CircuitBreakerMiddleware() middleware.Middleware
```

**为什么只有C端有？**
- C端用户量大，需要保护服务
- B端和O端操作频率低，不需要限流

---

### 3. ✅ 权限控制 (B端和O端)

**文件位置**:
- `review-c/internal/middleware/http.go`

**功能说明**:

| 端 | 允许的角色 | 说明 |
|---|---|---|
| C端 | `user` | 普通用户 |
| B端 | `business` | 商家 |
| O端 | `operator` | 运营人员 |

**关键函数**:
```go
// 角色权限验证
func RoleAuthMiddleware(allowedRoles []string) middleware.Middleware

// 可选认证（公开接口）
func OptionalAuthMiddleware() middleware.Middleware
```

---

### 4. ✅ 分布式链路追踪 (所有端)

**文件位置**:
- `review-c/internal/middleware/trace.go`

**功能说明**:
- 生成全局唯一的 TraceID
- 记录请求开始和结束时间
- 计算请求耗时
- 记录请求路径、方法、状态
- 支持向下游服务传递追踪信息

**输出示例**:
```
[TRACE] [review-c] Request Start | TraceID: xxx | SpanID: xxx | Method: POST | Path: /v1/review
[TRACE] [review-c] Request End | TraceID: xxx | SpanID: xxx | Duration: 15ms | Status: SUCCESS
```

**关键函数**:
```go
// 链路追踪中间件
func TraceMiddleware(serviceName string) middleware.Middleware

// 日志中间件
func LoggingMiddleware() middleware.Middleware

// 获取追踪信息
func GetTraceContext(ctx context.Context) (*TraceContext, bool)
```

---

### 5. ✅ 配置中心 (所有端)

**文件位置**:
- `review-c/internal/config/config.go`
- `review-c/configs/dynamic.json`

**功能说明**:
- 支持从本地 JSON 文件加载配置
- 支持配置热更新（30秒检查一次）
- 支持配置监听回调

**配置文件**:
```json
{
  "jwt": {
    "secret": "review-system-secret-key-2026",
    "expire_time": 24
  },
  "ratelimit": {
    "qps": 100,
    "burst": 150
  },
  "circuitbreaker": {
    "failure_threshold": 5,
    "success_threshold": 3,
    "timeout": 30
  }
}
```

**关键函数**:
```go
// 初始化配置中心
func InitConfigCenter(configPath string) error

// 加载JWT配置
func LoadJWTConfig() (*JWTConfig, error)

// 加载限流配置
func LoadRateLimitConfig() (*RateLimitConfig, error)
```

---

## 🔧 各端中间件配置对比

### C端 (review-c:8484)

```go
http.Middleware(
    recovery.Recovery(),           // 1. panic恢复
    middleware.TraceMiddleware(),   // 2. 链路追踪
    middleware.LoggingMiddleware(), // 3. 请求日志
    middleware.RateLimitMiddleware(),      // 4. 限流 ✅ C端特有
    middleware.CircuitBreakerMiddleware(), // 5. 熔断 ✅ C端特有
    validate.Validator(),           // 6. 参数校验
)
```

**特点**:
- 有认证，但部分接口可选
- 有限流熔断保护
- 面向普通用户，流量大

---

### B端 (review-b:8483)

```go
http.Middleware(
    recovery.Recovery(),           // 1. panic恢复
    middleware.TraceMiddleware(),   // 2. 链路追踪
    middleware.LoggingMiddleware(), // 3. 请求日志
    middleware.AuthMiddleware(),    // 4. JWT认证 ✅ 必须
    middleware.RoleAuthMiddleware([]string{"business"}), // 5. 角色控制 ✅ 仅商家
    validate.Validator(),           // 6. 参数校验
)
```

**特点**:
- 必须登录认证
- 仅允许商家角色
- 无限流熔断（操作频率低）

---

### O端 (review-o:8485)

```go
http.Middleware(
    recovery.Recovery(),           // 1. panic恢复
    middleware.TraceMiddleware(),   // 2. 链路追踪
    middleware.LoggingMiddleware(), // 3. 请求日志
    middleware.AuthMiddleware(),    // 4. JWT认证 ✅ 必须
    middleware.RoleAuthMiddleware([]string{"operator"}), // 5. 角色控制 ✅ 仅运营
    validate.Validator(),           // 6. 参数校验
)
```

**特点**:
- 必须登录认证
- 仅允许运营角色（最严格）
- 无限流熔断（操作频率极低）
- 需要审计日志

---

## 📁 新增文件清单

### review-c
```
internal/
├── middleware/
│   ├── auth.go          # JWT认证
│   ├── http.go          # HTTP中间件包装器
│   ├── ratelimit.go     # 限流熔断
│   └── trace.go         # 链路追踪
├── config/
│   └── config.go        # 配置中心
└── server/
    └── http.go          # 更新中间件链

configs/
└── dynamic.json         # 动态配置文件
```

### review-b
```
internal/
├── middleware/          # 从review-c复制
│   ├── auth.go
│   ├── http.go
│   ├── ratelimit.go
│   └── trace.go
├── config/              # 从review-c复制
│   └── config.go
└── server/
    └── http.go          # 更新中间件链

configs/
└── dynamic.json         # 从review-c复制
```

### review-o
```
internal/
├── middleware/          # 从review-c复制
│   ├── auth.go
│   ├── http.go
│   ├── ratelimit.go
│   └── trace.go
├── config/              # 从review-c复制
│   └── config.go
└── server/
    └── http.go          # 更新中间件链

configs/
└── dynamic.json         # 从review-c复制
```

---

## 🚀 使用方法

### 1. 生成 JWT Token

```go
// 为用户生成Token
token, err := middleware.GenerateToken(1001, "user")

// 为商家生成Token
token, err := middleware.GenerateToken(3001, "business")

// 为运营生成Token
token, err := middleware.GenerateToken(9001, "operator")
```

### 2. HTTP 请求头

```bash
# 需要认证的接口
curl -X POST http://127.0.0.1:8484/v1/review \
  -H "Authorization: Bearer {token}" \
  -H "Content-Type: application/json" \
  -d '{...}'

# 公开接口（不需要认证）
curl http://127.0.0.1:8484/v1/review/123
```

### 3. 查看链路追踪日志

服务启动后，控制台会输出：
```
[TRACE] [review-c] Request Start | TraceID: xxx | Method: POST | Path: /v1/review
[LOG] Request | Time: xxx | Method: POST | Path: /v1/review | UserID: 1001 | UserType: user
[TRACE] [review-c] Request End | TraceID: xxx | Duration: 15ms | Status: SUCCESS
```

---

## 📚 学习建议

### 第一阶段：理解当前代码
1. 阅读 `middleware/auth.go` 理解 JWT 实现
2. 阅读 `middleware/ratelimit.go` 理解限流熔断算法
3. 阅读 `middleware/trace.go` 理解链路追踪原理
4. 阅读 `config/config.go` 理解配置中心设计

### 第二阶段：实践练习
1. 使用 curl 测试认证接口
2. 观察限流效果（快速发送请求）
3. 查看链路追踪日志
4. 修改 `dynamic.json` 观察配置热更新

### 第三阶段：扩展功能
1. 添加 Redis 缓存中间件
2. 添加请求签名验证
3. 添加 IP 白名单/黑名单
4. 集成 Prometheus 监控

---

## ⚠️ 注意事项

1. **JWT Secret**: 当前使用硬编码密钥，生产环境应从配置中心读取
2. **限流配置**: 当前使用内存限流，分布式环境应使用 Redis
3. **配置中心**: 当前使用本地文件，生产环境应使用 Nacos/Apollo
4. **链路追踪**: 当前输出到控制台，生产环境应使用 Jaeger/Zipkin

---

## 🔗 相关文档

- [Kratos 中间件文档](https://go-kratos.dev/docs/component/middleware/)
- [JWT 官方文档](https://jwt.io/introduction)
- [熔断器模式](https://martinfowler.com/bliki/CircuitBreaker.html)
- [令牌桶算法](https://en.wikipedia.org/wiki/Token_bucket)
