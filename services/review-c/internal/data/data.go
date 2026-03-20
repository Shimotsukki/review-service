package data

import (
	"context"
	"fmt"
	"review-c/internal/conf"
	v1 "review-service/api/review/v1"

	"github.com/go-kratos/kratos/contrib/registry/consul/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/google/wire"
	"github.com/hashicorp/consul/api"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewDiscovery, NewReviewServiceClient, NewData, NewBusinessRepo, NewReviewRepo)

// Data .
type Data struct {
	// TODO wrapped database client
	// 嵌入一个gRPC Client ，通过这个Client去调用review-service服务
	rc  v1.ReviewClient
	log *log.Helper
}

// NewData .
func NewData(c *conf.Data, rc v1.ReviewClient, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
	}
	return &Data{
		rc:  rc,
		log: log.NewHelper(logger),
	}, cleanup, nil
}

// NewDiscovery 服务发现对象的构造函数
func NewDiscovery(conf *conf.Registry) registry.Discovery {
	fmt.Printf("[DEBUG] NewDiscovery called\n")
	// new consul client
	c := api.DefaultConfig()
	c.Address = conf.Consul.Address // 使用配置文件中注册中心的配置
	c.Scheme = conf.Consul.Scheme

	fmt.Printf("[DEBUG] Consul config: address=%s, scheme=%s\n", c.Address, c.Scheme)

	client, err := api.NewClient(c)
	if err != nil {
		panic(err)
	}
	// new dis with consul client
	dis := consul.New(client)
	fmt.Printf("[DEBUG] NewDiscovery: created consul discovery client\n")
	return dis
}

// NewReviewServiceClient 创建一个连接 review-service 的GRPC Client端
func NewReviewServiceClient(d registry.Discovery) v1.ReviewClient {
	fmt.Printf("[DEBUG] NewReviewServiceClient called\n")

	// 直接使用 IP 地址连接，不使用服务发现
	fmt.Printf("[DEBUG] Using direct connection to review-service at 127.0.0.1:9492\n")

	conn, err := grpc.DialInsecure(
		context.Background(),
		grpc.WithEndpoint("127.0.0.1:9492"),
		grpc.WithMiddleware(
			recovery.Recovery(),
			validate.Validator(),
		),
	)
	if err != nil {
		fmt.Printf("[DEBUG] Failed to create gRPC connection: %v\n", err)
		panic(err)
	}
	fmt.Printf("[DEBUG] NewReviewServiceClient: created gRPC connection\n")

	return v1.NewReviewClient(conn)
}
