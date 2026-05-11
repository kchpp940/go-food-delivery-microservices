package config

import (
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/grpc"
	products_service "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"

	"go.uber.org/fx"
)

type GrpcClientParams struct {
	fx.In
	Config *Config
}

type GrpcClients struct {
	CatalogWriteService grpc.GrpcClient
	CatalogReadService  grpc.GrpcClient
	ProductsService     products_service.ProductsServiceClient
}

func NewGrpcClients(params GrpcClientParams) (*GrpcClients, error) {
	if params.Config.AppOptions.ServiceName == "" || params.Config.MessageQueue.HostName == "" {
		return nil, fmt.Errorf("service config is missing required fields")
	}

	clients := &GrpcClients{}

	if dep, ok := params.Config.GrpcDependencies["catalogwriteservice"]; ok {
		client, err := grpc.NewGrpcClientFromAddress(dep.Address())
		if err != nil {
			return nil, fmt.Errorf("failed to create catalogwriteservice grpc client: %w", err)
		}
		clients.CatalogWriteService = client
		clients.ProductsService = products_service.NewProductsServiceClient(client.GetGrpcConnection())
	} else {
		return nil, fmt.Errorf("catalogwriteservice grpc dependency not found in config")
	}

	if dep, ok := params.Config.GrpcDependencies["catalogreadservice"]; ok {
		client, err := grpc.NewGrpcClientFromAddress(dep.Address())
		if err != nil {
			return nil, fmt.Errorf("failed to create catalogreadservice grpc client: %w", err)
		}
		clients.CatalogReadService = client
	}

	return clients, nil
}

func ProvideProductsServiceClient(clients *GrpcClients) products_service.ProductsServiceClient {
	return clients.ProductsService
}
