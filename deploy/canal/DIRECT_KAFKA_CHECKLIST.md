# Canal 直接投递 Kafka 配置清单

用于本项目切换到 `MySQL -> Canal -> Kafka -> review-job -> ES` 的最小配置。

## 1. canal.properties（Server 级）

关键配置如下：

```properties
canal.serverMode = kafka
canal.mq.servers = review-kafka:9092
canal.mq.topic = review-cdc
canal.mq.flatMessage = true
canal.mq.partitionsNum = 1
```

说明：
- `serverMode=kafka`：由 canal-server 直接作为 Kafka producer。
- `flatMessage=true`：输出扁平 JSON，`review-job` 直接可消费。
- `partitionsNum=1`：单分区保证全局顺序（简单但吞吐较低）。

## 2. instance.properties（Instance 级）

重点是订阅表范围：

```properties
canal.instance.filter.regex=review\\.review_info,review\\.review_reply_info,review\\.review_appeal_info
```

建议把三张业务表都纳入订阅，避免 ES 文档的 reply/appeal 字段无法增量更新。

## 3. review-job 消费配置

确认 topic 与 canal 一致：

```yaml
kafka:
  topic: "review-cdc"
```

## 4. 运行时约束

- 启动顺序建议：`mysql -> kafka -> canal-server -> review-job -> 业务服务`。
- 如果消息延迟异常，优先检查 Kafka lag、Canal 连接和订阅正则。
