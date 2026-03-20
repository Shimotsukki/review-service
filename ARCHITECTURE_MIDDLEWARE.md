# 中间件配合架构详解

> **文档目的**: 解释 MySQL、Redis、Elasticsearch、Canal、Kafka 等中间件如何配合工作  
> **适用对象**: 学习项目架构和代码实现细节  
> **更新时间**: 2026-03-09  
> **当前主链路说明**: 本项目现采用 `MySQL -> Canal -> Kafka -> review-job -> Elasticsearch`。

---

## 🏗️ 整体架构图

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              接入层 (Access Layer)                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────┐    ┌─────────────┐    ┌─────────────┐                    │
│   │  review-b   │    │  review-c   │    │  review-o   │                    │
│   │  (商家端)    │    │  (用户端)    │    │  (运营端)    │                    │
│   │  :8483      │    │  :8484      │    │  :8485      │                    │
│   └──────┬──────┘    └──────┬──────┘    └──────┬──────┘                    │
│          │                  │                  │                            │
│          │  HTTP/REST       │  HTTP/REST       │  HTTP/REST                 │
│          │                  │                  │                            │
└──────────┼──────────────────┼──────────────────┼────────────────────────────┘
           │                  │                  │
           └──────────────────┼──────────────────┘
                              │
                              ▼ gRPC
┌─────────────────────────────────────────────────────────────────────────────┐
│                            核心服务层 (Core Service)                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────────────────────────────────────────────────────────┐      │
│   │                     review-service                              │      │
│   │                      (评价核心服务)                              │      │
│   │                        :9492                                    │      │
│   │                                                                 │      │
│   │  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐         │      │
│   │  │  CreateReview│    │  GetReview  │    │ AuditReview │         │      │
│   │  └─────────────┘    └─────────────┘    └─────────────┘         │      │
│   └──────────┬──────────────────────────────────────────────────────┘      │
└──────────────┼──────────────────────────────────────────────────────────────┘
               │
               │ 写操作 (Create/Update/Delete)
               │
               ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                            数据层 (Data Layer)                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────────────────────────────────────────────────────────┐      │
│   │                         MySQL                                   │      │
│   │                      :13306 (3306)                              │      │
│   │                                                                 │      │
│   │  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐         │      │
│   │  │ review_info │    │review_reply │    │ review_tag  │         │      │
│   │  │  (评价主表)  │    │  (回复表)   │    │  (标签表)   │         │      │
│   │  └─────────────┘    └─────────────┘    └─────────────┘         │      │
│   └────────────────────────┬────────────────────────────────────────┘      │
└────────────────────────────┼────────────────────────────────────────────────┘
                             │
                             │ 数据变更 (INSERT/UPDATE/DELETE)
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                         CDC 数据同步层 (Change Data Capture)                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────────────────────────────────────────────────────────┐      │
│   │                     Canal Server                                │      │
│   │                       :11111                                    │      │
│   │                                                                 │      │
│   │  • 监听 MySQL binlog                                            │      │
│   │  • 解析数据变更事件                                              │      │
│   │  • 发送到 Kafka                                                  │      │
│   │                                                                 │      │
│   │  订阅表: review.review_info                                     │      │
│   └────────────────────────┬────────────────────────────────────────┘      │
└────────────────────────────┼────────────────────────────────────────────────┘
                             │
                             │ 数据变更事件 (JSON/Protobuf)
                             │ Topic: review-cdc
                             ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                         消息队列层 (Message Queue)                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────────────────────────────────────────────────────────┐      │
│   │                        Kafka                                    │      │
│   │                      :9092                                      │      │
│   │                                                                 │      │
│   │  Topic: review-cdc                                              │      │
│   │  Partition: 3                                                   │      │
│   │  Replication: 1                                                 │      │
│   │                                                                 │      │
│   │  消息格式:                                                      │      │
│   │  {                                                              │      │
│   │    "database": "review",                                        │      │
│   │    "table": "review_info",                                      │      │
│   │    "type": "INSERT/UPDATE/DELETE",                              │      │
│   │    "data": { ... },                                             │      │
│   │    "old": { ... }                                               │      │
│   │  }                                                              │      │
│   └────────────────────────┬────────────────────────────────────────┘      │
└────────────────────────────┼────────────────────────────────────────────────┘
                             │
                             │ 消费消息
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                         异步消费层 (Async Worker)                            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────────────────────────────────────────────────────────┐      │
│   │                     review-job                                  │      │
│   │                    (CDC 消费任务)                                │      │
│   │                                                                 │      │
│   │  功能:                                                          │      │
│   │  1. 消费 Kafka 消息                                             │      │
│   │  2. 解析数据变更事件                                             │      │
│   │  3. upsert 到 Elasticsearch                                     │      │
│   │  4. 失败重试/日志告警                                            │      │
│   └────────────────────────┬────────────────────────────────────────┘      │
└────────────────────────────┼────────────────────────────────────────────────┘
                             │
                             │ 同步数据
                             │
                             │
                             ▼
                    ┌───────────────┐
                    │ Elasticsearch │
                    │    :9200      │
                    │               │
                    │ • 全文搜索     │
                    │ • 复杂查询     │
                    │ • 数据分析     │
                    └───────────────┘
```

---

## 📊 各中间件职责说明

### 1. MySQL - 主数据库

**职责**: 数据的持久化存储，唯一数据源 (Single Source of Truth)

**存储内容**:
- `review_info`: 评价主表（用户ID、订单ID、评分、内容等）
- `review_reply`: 商家回复表
- `review_tag`: 评价标签表

**为什么选MySQL**:
- 事务支持（ACID），保证数据一致性
- 关系型数据，适合评价业务的多表关联
- 成熟的运维工具和生态

**在项目中的使用**:
```yaml
# configs/config.yaml
data:
  database:
    driver: mysql
    source: root:root1234@tcp(127.0.0.1:13306)/review?charset=utf8mb4&parseTime=True
```

---

### 2. Redis - 缓存层

**职责**: 缓存热点数据，提高读取性能

**缓存内容**:
- 热门评价列表
- 用户最近评价
- 商家评分统计
- 分布式锁（防止重复提交）
- 限流计数器

**为什么选Redis**:
- 内存存储，读写性能极高（10w+ QPS）
- 支持多种数据结构（String、Hash、List、Set、Sorted Set）
- 支持过期时间，自动清理

**在项目中的使用**:
```yaml
# configs/config.yaml
data:
  redis:
    addr: 127.0.0.1:6379
    read_timeout: 0.2s
    write_timeout: 0.2s
```

**典型使用场景**:
```go
// 查询时先查Redis
func (r *reviewRepo) GetReview(ctx context.Context, reviewID int64) (*biz.ReviewInfo, error) {
    // 1. 先查Redis缓存
    cacheKey := fmt.Sprintf("review:%d", reviewID)
    if data, err := r.data.redis.Get(ctx, cacheKey).Result(); err == nil {
        // 缓存命中，直接返回
        return parseReview(data), nil
    }
    
    // 2. 缓存未命中，查MySQL
    review, err := r.data.db.Query(...)
    
    // 3. 写入Redis缓存（设置过期时间）
    r.data.redis.Set(ctx, cacheKey, review, 10*time.Minute)
    
    return review, nil
}
```

---

### 3. Elasticsearch (ES) - 搜索引擎

**职责**: 全文搜索、复杂查询、数据分析

**存储内容**:
- 评价内容的倒排索引
- 支持分词搜索（如搜索"质量好"）
- 支持聚合统计（如按评分分组）

**为什么选ES**:
- 强大的全文搜索能力（基于倒排索引）
- 支持中文分词（IK分词器）
- 支持复杂的过滤和聚合查询
- 水平扩展能力强

**典型使用场景**:
```json
// 搜索包含"质量好"的评价
POST /review_index/_search
{
  "query": {
    "match": {
      "content": "质量好"
    }
  },
  "filter": {
    "range": {
      "score": { "gte": 4 }
    }
  }
}
```

---

### 4. Canal - 数据变更监听

**职责**: 监听MySQL的binlog，捕获数据变更事件

**工作原理**:
1. 伪装成MySQL的从库（Slave）
2. 读取主库的binlog日志
3. 解析binlog，提取数据变更（INSERT/UPDATE/DELETE）
4. 将变更事件发送到Kafka

**为什么选Canal**:
- 阿里巴巴开源，成熟稳定
- 无侵入性，不需要修改业务代码
- 实时性高（毫秒级延迟）
- 支持数据过滤和路由

**在项目中的配置**:
```yaml
# docker-compose.yml
canal-server:
  environment:
    canal.auto.scan: "false"
    canal.destinations: example
    canal.instance.master.address: mysql:3306
    canal.instance.dbUsername: root
    canal.instance.dbPassword: root1234
    canal.instance.filter.regex: review\.review_info  # 只监听review_info表
    canal.mq.topic: review-cdc  # 发送到Kafka的topic
    canal.mq.servers: kafka:9092
    canal.serverMode: kafka  # 发送到Kafka
```

**Canal消息格式**:
```json
{
  "database": "review",
  "table": "review_info",
  "type": "INSERT",
  "ts": 1710000000,
  "data": {
    "review_id": 1001,
    "user_id": 2001,
    "content": "商品质量很好",
    "score": 5,
    "status": 10
  }
}
```

---

### 5. Kafka - 消息队列

**职责**: 异步消息传输，解耦数据生产者和消费者

**在项目中的作用**:
1. **Canal → Kafka**: Canal将数据变更事件发送到Kafka
2. **Kafka → review-job**: review-job消费消息并同步到ES

**为什么选Kafka**:
- 高吞吐量（百万级TPS）
- 持久化存储，消息不丢失
- 支持消费者组，方便扩展
- 支持消息回溯

**Topic设计**:
```
Topic: review-cdc
├── Partition 0: 用户相关变更
├── Partition 1: 商家相关变更
└── Partition 2: 运营相关变更
```

---

### 6. review-job - 数据同步服务

**职责**: 消费Kafka消息，同步数据到ES

**工作流程**:
```
┌─────────┐     ┌─────────┐     ┌─────────────┐     ┌─────────────┐
│  Kafka  │────▶│ 消费消息 │────▶│  解析事件   │────▶│  upsert ES  │
│         │     │         │     │             │     │             │
│review-cdc│     │         │     │  INSERT     │     │  DELETE ES  │
└─────────┘     └─────────┘     │  UPDATE     │     │             │
                                │  DELETE     │     │  失败重试    │
                                └─────────────┘     └─────────────┘
```

**为什么需要异步消费服务**:
- 解耦：业务服务不需要关心ES的更新
- 异步：不阻塞主业务流程
- 容错：失败可以重试
- 可扩展：可以独立扩容

---

## 🔄 数据流完整流程

### 场景1: 用户创建评价

```
用户 (review-c:8484)
    │
    │ POST /v1/review
    ▼
┌─────────────────────────────────────┐
│ 1. 参数校验                          │
│ 2. JWT认证                           │
│ 3. 限流检查                          │
└─────────────────────────────────────┘
    │
    │ gRPC CreateReview
    ▼
review-service:9492
    │
    │ 写入
    ▼
MySQL (review_info表)
    │ INSERT INTO review_info ...
    │
    │ binlog变更
    ▼
Canal Server
    │ 解析binlog
    │
    │ 发送消息
    ▼
Kafka (topic: review-cdc)
    │
    │ 消费消息
    ▼
review-job
    │
    ├──────────────┬──────────────┐
    ▼              ▼              ▼
Elasticsearch   Redis         Notification
(建立索引)      (更新缓存)     (发送通知)
```

**时序说明**:
1. T+0ms: 用户提交评价请求
2. T+10ms: review-service写入MySQL
3. T+20ms: 返回成功响应给用户
4. T+50ms: Canal捕获binlog变更
5. T+100ms: 消息发送到Kafka
6. T+200ms: review-job消费消息
7. T+300ms: 同步到ES

**关键点**:
- 用户收到成功响应时，数据可能还未同步到ES（最终一致性）
- 如果立即搜索，可能搜不到（需要延迟几百毫秒）

---

### 场景2: 用户查询评价

```
用户 (review-c:8484)
    │
    │ GET /v1/review/{reviewID}
    ▼
┌─────────────────────────────────────┐
│ 1. 参数校验                          │
│ 2. 可选认证                          │
│ 3. 限流检查                          │
└─────────────────────────────────────┘
    │
    │ 查询
    ▼
Redis ?
    │
    ├─命中────▶ 直接返回
    │
    └─未命中
        │
        ▼
    MySQL (review_info表)
        │
        ▼
    写入Redis缓存
        │
        ▼
    返回数据
```

**缓存策略**:
- 先查Redis，命中直接返回
- 未命中查MySQL
- 写入Redis（设置10分钟过期）

---

### 场景3: 商家回复评价

```
商家 (review-b:8483)
    │
    │ POST /v1/review/{reviewID}/reply
    ▼
┌─────────────────────────────────────┐
│ 1. JWT认证 (必须是business角色)       │
│ 2. 权限检查                          │
└─────────────────────────────────────┘
    │
    │ gRPC ReplyReview
    ▼
review-service:9492
    │
    │ 写入
    ▼
MySQL (review_reply表)
    │
    │ binlog变更
    ▼
Canal Server
    │
    ▼
Kafka
    │
    ▼
review-job
    │
    ▼
Elasticsearch
(更新索引)
```

---

### 场景4: 运营审核评价

```
运营 (review-o:8485)
    │
    │ POST /v1/operation/audit
    ▼
┌─────────────────────────────────────┐
│ 1. JWT认证 (必须是operator角色)       │
│ 2. 权限检查                          │
└─────────────────────────────────────┘
    │
    │ gRPC AuditReview
    ▼
review-service:9492
    │
    │ 更新状态
    ▼
MySQL (review_info表)
    │ UPDATE review_info SET status=20 ...
    │
    │ binlog变更
    ▼
Canal Server
    │
    ▼
Kafka
    │
    ▼
review-job
    │
    ▼
Elasticsearch
(更新状态)
```

---

## 🎯 架构设计要点

### 1. 最终一致性 (Eventual Consistency)

**问题**: MySQL、Redis、ES之间的数据如何保证一致？

**解决方案**:
```
MySQL ──▶ Canal ──▶ Kafka ──▶ review-job ──▶ ES
  │                                              │
  │──────────── 最终一致性 ────────────────────────│
```

- MySQL是唯一的"真相源"（Single Source of Truth）
- ES和Redis是MySQL的副本，通过CDC同步
- 允许短暂的不一致（几百毫秒）
- 通过重试机制保证最终一致

---

### 2. 读写分离

**读操作**:
- 先查Redis缓存
- 缓存未命中查MySQL
- 复杂搜索查ES

**写操作**:
- 只写MySQL
- 通过Canal异步同步到ES和Redis

**好处**:
- 写操作不阻塞（异步同步）
- 读操作性能高（缓存+搜索引擎）

---

### 3. 容错设计

**如果Canal挂了**:
- MySQL继续正常工作
- 数据变更不会丢失（binlog保留）
- Canal恢复后会继续同步

**如果Kafka挂了**:
- Canal会缓存消息（内存或磁盘）
- 或者降级为直接写sync服务

**如果review-job挂了**:
- Kafka会保留消息（默认7天）
- review-job恢复后继续消费
- 不会丢失数据

**如果ES挂了**:
- 搜索功能不可用
- 但MySQL和Redis正常工作
- 可以降级为只从MySQL查询

---

## 📁 相关配置文件

### 1. MySQL 配置
```yaml
# deploy/docker-compose.yml
mysql:
  image: mysql:8.0
  ports:
    - "13306:3306"
  environment:
    MYSQL_ROOT_PASSWORD: root1234
    MYSQL_DATABASE: review
```

### 2. Redis 配置
```yaml
# deploy/docker-compose.yml
redis:
  image: redis:7.2
  ports:
    - "6379:6379"
```

### 3. Canal 配置
```yaml
# deploy/docker-compose.yml
canal-server:
  image: canal/canal-server:v1.1.7
  environment:
    canal.instance.master.address: mysql:3306
    canal.instance.filter.regex: review\.review_info
    canal.mq.topic: review-cdc
    canal.serverMode: kafka
```

### 4. Kafka 配置
```yaml
# deploy/docker-compose.yml
kafka:
  image: confluentinc/cp-kafka:7.3.2
  ports:
    - "9092:9092"
  environment:
    KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
```

### 5. ES 配置
```yaml
# deploy/docker-compose.yml
elasticsearch:
  image: docker.elastic.co/elasticsearch/elasticsearch:8.11.3
  ports:
    - "9200:9200"
  environment:
    - discovery.type=single-node
    - xpack.security.enabled=false
```

---

## 🔍 监控和排查

### 1. 查看MySQL数据
```bash
mysql -h 127.0.0.1 -P 13306 -u root -p
USE review;
SELECT * FROM review_info LIMIT 10;
```

### 2. 查看Redis数据
```bash
redis-cli -h 127.0.0.1 -p 6379
KEYS review:*
GET review:1001
```

### 3. 查看ES数据
```bash
curl http://127.0.0.1:9200/review_index/_search
```

### 4. 查看Kafka消息
```bash
# 进入Kafka容器
docker exec -it review-kafka bash

# 消费消息
kafka-console-consumer --bootstrap-server localhost:9092 --topic review-cdc --from-beginning
```

### 5. 查看Canal日志
```bash
docker logs review-canal
```

---

## 💡 学习建议

### 第一阶段: 理解单组件
1. **MySQL**: 理解评价表结构和索引设计
2. **Redis**: 理解缓存策略和过期时间
3. **ES**: 理解倒排索引和分词
4. **Canal**: 理解binlog和CDC原理
5. **Kafka**: 理解Topic、Partition、Consumer Group

### 第二阶段: 理解数据流
1. 画出创建评价的完整数据流
2. 画出查询评价的完整数据流
3. 理解最终一致性的概念

### 第三阶段: 实践操作
1. 手动修改MySQL数据，观察Canal日志
2. 查看Kafka中的消息内容
3. 停止review-job，观察消息堆积
4. 启动review-job，观察消息消费

---

## 📚 相关文档

- [Canal 官方文档](https://github.com/alibaba/canal/wiki)
- [Kafka 官方文档](https://kafka.apache.org/documentation/)
- [Elasticsearch 官方文档](https://www.elastic.co/guide/en/elasticsearch/reference/current/index.html)
- [Redis 官方文档](https://redis.io/documentation)

---

**文档完成时间**: 2026-03-08  
**文档版本**: v1.0
