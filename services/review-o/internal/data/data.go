package data

import (
	"context"
	"fmt"
	"os"
	"review-o/internal/conf"
	v1 "review-service/api/review/v1"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/go-kratos/kratos/contrib/registry/consul/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"

	consulAPI "github.com/hashicorp/consul/api"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewDiscovery, NewReviewServiceClient, NewData, NewOperationRepo)

// Data .
type Data struct {
	rc      v1.ReviewClient
	es      *elasticsearch.TypedClient
	esIndex string
	rdb     *redis.Client
	log     *log.Helper
}

// NewData .
func NewData(c *conf.Data, rc v1.ReviewClient, logger log.Logger) (*Data, func(), error) {
	esAddr := strings.TrimSpace(os.Getenv("ES_ADDR"))
	if esAddr == "" {
		esAddr = "http://127.0.0.1:9200"
	}
	esClient, err := elasticsearch.NewTypedClient(elasticsearch.Config{
		Addresses: []string{esAddr},
	})
	if err != nil {
		return nil, nil, err
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		ReadTimeout:  c.Redis.ReadTimeout.AsDuration(),
		WriteTimeout: c.Redis.WriteTimeout.AsDuration(),
	})
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
		_ = rdb.Close()
	}
	return &Data{
		rc:      rc,
		es:      esClient,
		esIndex: "review",
		rdb:     rdb,
		log:     log.NewHelper(logger),
	}, cleanup, nil
}

func NewDiscovery(conf *conf.Registry) registry.Discovery {
	fmt.Printf("[DEBUG review-o] NewDiscovery called\n")
	c := consulAPI.DefaultConfig()
	c.Address = conf.Consul.Address
	c.Scheme = conf.Consul.Scheme
	fmt.Printf("[DEBUG review-o] Consul config: address=%s, scheme=%s\n", c.Address, c.Scheme)
	cli, err := consulAPI.NewClient(c)
	if err != nil {
		panic(err)
	}
	r := consul.New(cli, consul.WithHealthCheck(false))
	fmt.Printf("[DEBUG review-o] NewDiscovery: created consul discovery client\n")
	return r
}

func NewReviewServiceClient(d registry.Discovery) v1.ReviewClient {
	fmt.Printf("[DEBUG review-o] NewReviewServiceClient called\n")

	// 直接使用 IP 地址连接，不使用服务发现
	fmt.Printf("[DEBUG review-o] Using direct connection to review-service at 127.0.0.1:9492\n")

	conn, err := grpc.DialInsecure(
		context.Background(),
		grpc.WithEndpoint("127.0.0.1:9492"),
		grpc.WithMiddleware(
			recovery.Recovery(),
		),
	)
	if err != nil {
		fmt.Printf("[DEBUG review-o] Failed to create gRPC connection: %v\n", err)
		panic(err)
	}
	fmt.Printf("[DEBUG review-o] NewReviewServiceClient: created gRPC connection\n")

	return v1.NewReviewClient(conn)
}
