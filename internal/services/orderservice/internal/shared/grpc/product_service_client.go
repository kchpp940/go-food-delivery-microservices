package grpc

import (
	"context"
	"fmt"
	"time"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"
	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"

	uuid "github.com/satori/go.uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GrpcProductServiceClient struct {
	client  productsService.ProductsServiceClient
	logger  logger.Logger
	timeout time.Duration
}

func NewGrpcProductServiceClient(
	conn *grpc.ClientConn,
	logger logger.Logger,
) contracts.ProductServiceClient {
	return &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  logger,
		timeout: 5 * time.Second,
	}
}

func (g *GrpcProductServiceClient) GetProductById(
	ctx context.Context,
	productId uuid.UUID,
) (*contracts.ProductDto, error) {
	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	req := &productsService.GetProductByIdReq{
		ProductId: productId.String(),
	}

	res, err := g.client.GetProductById(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if !ok {
			g.logger.Errorw(
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] error getting product with id: %s", productId),
				logger.Fields{"error": err, "productId": productId},
			)
			return nil, customErrors.NewInternalServerErrorWrap(
				err,
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] error getting product with id: %s", productId),
			)
		}

		switch st.Code() {
		case codes.NotFound:
			g.logger.Errorw(
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] product not found with id: %s", productId),
				logger.Fields{"productId": productId},
			)
			return nil, customErrors.NewNotFoundErrorWrap(
				err,
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] product not found with id: %s", productId),
			)
		case codes.DeadlineExceeded, codes.Canceled:
			g.logger.Errorw(
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] timeout or canceled getting product with id: %s", productId),
				logger.Fields{"error": err, "productId": productId},
			)
			return nil, customErrors.NewBadRequestErrorWrap(
				err,
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] timeout getting product with id: %s", productId),
			)
		default:
			g.logger.Errorw(
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] error getting product with id: %s, code: %s", productId, st.Code()),
				logger.Fields{"error": err, "productId": productId, "code": st.Code()},
			)
			return nil, customErrors.NewInternalServerErrorWrap(
				err,
				fmt.Sprintf("[GrpcProductServiceClient_GetProductById] error getting product with id: %s", productId),
			)
		}
	}

	if res == nil || res.Product == nil {
		g.logger.Errorw(
			fmt.Sprintf("[GrpcProductServiceClient_GetProductById] product service returned empty response for id: %s", productId),
			logger.Fields{"productId": productId},
		)
		return nil, customErrors.NewNotFoundError(
			fmt.Sprintf("[GrpcProductServiceClient_GetProductById] product not found with id: %s", productId),
		)
	}

	parsedProductId, err := uuid.FromString(res.Product.ProductId)
	if err != nil {
		g.logger.Errorw(
			fmt.Sprintf("[GrpcProductServiceClient_GetProductById] error parsing product id: %s", res.Product.ProductId),
			logger.Fields{"error": err, "productId": res.Product.ProductId},
		)
		return nil, customErrors.NewInternalServerErrorWrap(
			err,
			fmt.Sprintf("[GrpcProductServiceClient_GetProductById] error parsing product id: %s", res.Product.ProductId),
		)
	}

	return &contracts.ProductDto{
		ProductId:   parsedProductId,
		Name:        res.Product.Name,
		Description: res.Product.Description,
		Price:       res.Product.Price,
	}, nil
}
