# Review System Complete

该目录是基于课程各个 `lesson` 代码整合出的“可整体阅读”的版本，目标是把核心业务、异步链路和环境配置放在同一个项目下，降低阅读与运行门槛。

## 目录说明

- `services/review-service`: 评价核心服务（C/B/O 共用的领域能力，MySQL + Redis + ES）
- `services/review-b`: 商家端接入服务（回复、申诉、商家查看评价）
- `services/review-o`: 运营端接入服务（审核、运营查看评价）
- `services/review-job`: Kafka 消费并写入 ES 的异步任务（原 `review-task` 职责）
- `deploy`: 一体化本地依赖环境（MySQL/Redis/Consul/Kafka/Canal/ES）

## 快速启动（本地）

1. 启动基础依赖

```bash
cd deploy
docker compose up -d
```

2. 依次启动服务（新开终端）

```bash
cd services/review-service && go run ./cmd/review-service
cd services/review-b && go run ./cmd/review-b
cd services/review-o && go run ./cmd/review-o
cd services/review-job && go run ./cmd/review-job
```

3. 核心接口示例

- C 端创建评价：`POST /v1/review`（review-service）
- C 端查看用户评价：`GET /v1/{userID}/reviews`（review-service）
- C 端查看店铺评价：`GET /v1/store/{storeID}/reviews?page=1&size=10`（新增，Redis + ES）
- B 端回复评价：`POST /b/v1/review/reply`（review-b）
- B 端申诉评价：`POST /b/v1/review/appeal`（review-b）
- B 端查看店铺评价：`GET /b/v1/store/{storeID}/reviews?page=1&size=10`（新增）
- O 端审核评价：`POST /o/v1/review/audit`（review-o）
- O 端审核申诉：`POST /o/v1/appeal/audit`（review-o）
- O 端查看评价详情：`GET /o/v1/review/{reviewID}`（新增）
- O 端查看店铺评价：`GET /o/v1/store/{storeID}/reviews?page=1&size=10`（新增）

## CDC 数据同步链路

项目采用 Canal + Kafka + Elasticsearch 实现评价数据的实时同步：

```
MySQL → Canal → Kafka → review-job → Elasticsearch
```

**各组件职责：**
- **Canal Server**: 监听 MySQL binlog，并直接投递到 Kafka
- **Kafka**: 消息队列，保证数据顺序性和可靠性
- **review-job**: Kafka 消费者，将数据写入 Elasticsearch
- **Elasticsearch**: 搜索引擎，支撑商家侧评价检索

> 当前标准模式为 **Canal 直投 Kafka**，启动 `review-job` 即可完成 CDC 消费与 ES 同步。

**顺序性保证：**
- Canal 配置单分区（`canal.mq.partitionsNum=1`）
- 所有变更事件发送到同一 Kafka 分区
- review-job 顺序消费，确保端到端数据一致性

## 业务闭环补充

课程目标中的评价链路在本目录已补齐为：

1. 用户发表评价（待审核）
2. 运营审核评价（通过/驳回）
3. 商家查看评价并可回复
4. 商家对不合理评价发起申诉
5. 运营审核申诉（通过则隐藏评价）
6. CDC 实时同步评价数据到 ES：Canal 直接将 binlog 变更投递到 Kafka → review-job 消费并写入 ES，支撑商家侧检索

详细设计见 `docs/business-closure.md`。
