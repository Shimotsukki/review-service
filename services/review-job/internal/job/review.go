package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"review-job/internal/conf"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

// JobWorker 自定义执行job的结构体，实现 transport.Server
type JobWorker struct {
	kafkaReader *kafka.Reader
	esClient    *ESClient
	rdb         *redis.Client
	aggregator  *ReviewAggregator
	log         *log.Helper
}

type ESClient struct {
	*elasticsearch.TypedClient
	index string
}

func NewJobWorker(kafkaReader *kafka.Reader, esClient *ESClient, rdb *redis.Client, aggregator *ReviewAggregator, logger log.Logger) *JobWorker {
	return &JobWorker{
		kafkaReader: kafkaReader,
		esClient:    esClient,
		rdb:         rdb,
		aggregator:  aggregator,
		log:         log.NewHelper(logger),
	}
}

func NewKafkaReader(cfg *conf.Kafka) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.Brokers,
		GroupID: cfg.GroupId,
		Topic:   cfg.Topic,
	})
}

func NewESClient(cfg *conf.Elasticsearch) (*ESClient, error) {
	c := elasticsearch.Config{
		Addresses: cfg.Addresses,
	}
	client, err := elasticsearch.NewTypedClient(c)
	if err != nil {
		return nil, err
	}
	return &ESClient{
		TypedClient: client,
		index:       cfg.Index,
	}, nil
}

func NewRedisClient(cfg *conf.Data) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         cfg.Redis.Addr,
		ReadTimeout:  cfg.Redis.ReadTimeout.AsDuration(),
		WriteTimeout: cfg.Redis.WriteTimeout.AsDuration(),
	})
}

// Msg 定义kafka中接收到的数据（Canal CDC flat message）
type Msg struct {
	Type     string                   `json:"type"`
	Database string                   `json:"database"`
	Table    string                   `json:"table"`
	IsDdl    bool                     `json:"isDdl"`
	Ts       int64                    `json:"ts"`
	Data     []map[string]interface{} `json:"data"`
	Old      []map[string]interface{} `json:"old"`
}

// Start kratos程序启动之后会调用的方法
func (jw JobWorker) Start(ctx context.Context) error {
	jw.log.Debug("JobWorker start....")
	for {
		// FetchMessage 不自动提交 offset，处理成功后才手动 Commit
		m, err := jw.kafkaReader.FetchMessage(ctx)
		if errors.Is(err, context.Canceled) {
			return nil
		}
		if err != nil {
			jw.log.Errorf("fetchMessage from kafka failed, err:%v", err)
			break
		}
		jw.log.Debugf("message at topic/partition/offset %v/%v/%v: %s = %s\n", m.Topic, m.Partition, m.Offset, string(m.Key), string(m.Value))

		msg := new(Msg)
		if err := json.Unmarshal(m.Value, msg); err != nil {
			jw.log.Errorf("unmarshal msg from kafka failed, err:%v", err)
			// 反序列化失败的消息无法重试，直接提交跳过
			_ = jw.kafkaReader.CommitMessages(ctx, m)
			continue
		}
		msg.normalize()

		if err := jw.handleCDCMessage(ctx, msg); err != nil {
			// 处理失败：记录 DLQ 日志，不提交 offset，下次重新消费
			jw.log.Errorf("[DLQ] handle cdc message failed, will retry. err:%v, table:%s, type:%s, offset:%d, value:%s",
				err, msg.Table, msg.Type, m.Offset, string(m.Value))
			continue
		}

		// 处理成功，提交 offset
		if err := jw.kafkaReader.CommitMessages(ctx, m); err != nil {
			jw.log.Errorf("commit kafka message failed, err:%v", err)
		}
	}
	return nil
}

// Stop kratos结束之后会调用的
func (jw JobWorker) Stop(context.Context) error {
	jw.log.Debug("JobWorker stop....")
	return jw.kafkaReader.Close()
}

func (jw JobWorker) handleCDCMessage(ctx context.Context, msg *Msg) error {
	ops, err := jw.aggregator.BuildOperations(msg)
	if err != nil {
		return err
	}
	if len(ops) == 0 {
		jw.log.Debugf("skip cdc message without effective operations, table:%s type:%s", msg.Table, msg.Type)
		return nil
	}
	for _, op := range ops {
		if op.Delete {
			if err := jw.deleteDocumentByID(op.ReviewID); err != nil {
				return err
			}
		} else {
			if err := jw.upsertDocument(op.ReviewID, op.Doc); err != nil {
				return err
			}
		}
		// ES 操作成功后，清除 Redis 缓存（二次兜底）
		jw.invalidateCache(ctx, op)
	}
	return nil
}

// upsertDocument 使用 ES Update + doc_as_upsert，避免覆盖已有字段。
func (jw JobWorker) upsertDocument(reviewID int64, doc map[string]interface{}) error {
	if reviewID <= 0 {
		return fmt.Errorf("invalid review id")
	}
	if len(doc) == 0 {
		return nil
	}
	resp, err := jw.esClient.Update(jw.esClient.index, fmt.Sprintf("%d", reviewID)).
		Doc(doc).
		DocAsUpsert(true).
		Do(context.Background())
	if err != nil {
		return err
	}
	jw.log.Debugf("result:%#v\n", resp.Result)
	return nil
}

func (jw JobWorker) deleteDocumentByID(reviewID int64) error {
	resp, err := jw.esClient.Delete(jw.esClient.index, fmt.Sprintf("%d", reviewID)).Do(context.Background())
	if err != nil {
		return err
	}
	jw.log.Debugf("delete result:%v\n", resp.Result)
	return nil
}

// invalidateCache ES 同步完成后清除 review-service 侧的 Redis 缓存。
func (jw JobWorker) invalidateCache(ctx context.Context, op ESOperation) {
	// 始终清除详情缓存
	if err := jw.rdb.Del(ctx, fmt.Sprintf("review:detail:%d", op.ReviewID)).Err(); err != nil {
		jw.log.Warnf("invalidate detail cache failed: %v", err)
	}

	// 清除维度列表缓存
	if op.UserID > 0 {
		jw.deleteCacheByPattern(ctx, fmt.Sprintf("review:user:%d:*", op.UserID))
	}
	if op.StoreID > 0 {
		jw.deleteCacheByPattern(ctx, fmt.Sprintf("review:store:%d:*", op.StoreID))
	}
}

func (jw JobWorker) deleteCacheByPattern(ctx context.Context, pattern string) {
	var cursor uint64
	for {
		keys, next, err := jw.rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			jw.log.Warnf("scan cache keys failed, pattern:%s err:%v", pattern, err)
			return
		}
		if len(keys) > 0 {
			if err := jw.rdb.Del(ctx, keys...).Err(); err != nil {
				jw.log.Warnf("delete cache keys failed, keys:%v err:%v", keys, err)
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
}

func (m *Msg) normalize() {
	m.Type = strings.ToUpper(strings.TrimSpace(m.Type))
	m.Database = strings.TrimSpace(m.Database)
	m.Table = strings.TrimSpace(m.Table)
	if m.Data == nil {
		m.Data = make([]map[string]interface{}, 0)
	}
	if m.Old == nil {
		m.Old = make([]map[string]interface{}, 0)
	}
}
