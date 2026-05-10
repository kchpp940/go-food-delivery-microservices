package services

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts"
	domainExceptions "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/exceptions/domain_exceptions"

	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
)

type productService struct {
	log        logger.Logger
	grpcClient productsService.ProductsServiceClient
}

func NewProductService(
	log logger.Logger,
	grpcClient productsService.ProductsServiceClient,
) contracts.ProductService {
	return &productService{
		log:        log,
		grpcClient: grpcClient,
	}
}

func (s *productService) ValidateProductsAvailability(ctx context.Context, productIds []string) error {
	if s.grpcClient == nil {
		s.log.Error("[productService.ValidateProductsAvailability] product service gRPC client is not configured")
		return domainExceptions.NewProductServiceUnavailableError()
	}

	for _, productId := range productIds {
		req := &productsService.GetProductByIdReq{
			ProductId: productId,
		}

		res, err := s.grpcClient.GetProductById(ctx, req)
		if err != nil {
			s.log.Errorw(
				"[productService.ValidateProductsAvailability] error getting product from service",
				logger.Fields{"ProductId": productId, "Error": err},
			)
			return domainExceptions.NewProductServiceUnavailableError()
		}

		if res == nil || res.Product == nil {
			s.log.Errorw(
				"[productService.ValidateProductsAvailability] product not found",
				logger.Fields{"ProductId": productId},
			)
			return domainExceptions.NewProductUnavailableError(productId)
		}

		if !res.Product.IsAvailable {
			s.log.Infow(
				"[productService.ValidateProductsAvailability] product is not available for sale",
				logger.Fields{"ProductId": productId},
			)
			return domainExceptions.NewProductUnavailableError(productId)
		}
	}

	return nil
}
