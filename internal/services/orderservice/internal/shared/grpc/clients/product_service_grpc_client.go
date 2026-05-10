package grpcclients

import (
	"context"
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const productServiceDialTimeout = 10 * time.Second

type ProductServiceGrpcClientConfig struct {
	Host string
	Port string
}

func NewProductServiceGrpcClient(
	config *ProductServiceGrpcClientConfig,
	logger logger.Logger,
) (productsService.ProductsServiceClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), productServiceDialTimeout)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		fmt.Sprintf("%s%s", config.Host, config.Port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		logger.Errorf("failed to connect to product service at %s%s: %v", config.Host, config.Port, err)
		return nil, err
	}

	logger.Infof("successfully connected to product service at %s%s", config.Host, config.Port)

	return productsService.NewProductsServiceClient(conn), nil
}
