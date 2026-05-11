package clients

import (
	"context"

	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"
)

type ProductServiceClient interface {
	GetProductById(ctx context.Context, productId string) (*productsService.Product, error)
}
