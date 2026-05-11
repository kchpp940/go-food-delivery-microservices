package clients

import (
	"context"
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/clients"
	grpcProductsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductServiceGrpcClient struct {
	client grpcProductsService.ProductsServiceClient
	log    logger.Logger
}

func NewProductServiceGrpcClient(
	conn *grpc.ClientConn,
	log logger.Logger,
) productsService.ProductServiceClient {
	client := grpcProductsService.NewProductsServiceClient(conn)
	return &ProductServiceGrpcClient{client: client, log: log}
}

func (p *ProductServiceGrpcClient) GetProductById(
	ctx context.Context,
	productId string,
) (*grpcProductsService.Product, error) {
	res, err := p.client.GetProductById(ctx, &grpcProductsService.GetProductByIdReq{ProductId: productId})
	if err != nil {
		st, ok := status.FromError(err)
		if !ok {
			return nil, customErrors.NewInternalServerErrorWrap(
				err,
				fmt.Sprintf("[ProductServiceGrpcClient_GetProductById] error getting product with id: %s", productId),
			)
		}

		switch st.Code() {
		case codes.NotFound:
			return nil, customErrors.NewNotFoundErrorWrap(
				err,
				fmt.Sprintf("[ProductServiceGrpcClient_GetProductById] product with id: %s not found", productId),
			)
		case codes.Unavailable:
			return nil, customErrors.NewBadRequestErrorWrap(
				err,
				"[ProductServiceGrpcClient_GetProductById] catalog service is unavailable",
			)
		default:
			return nil, customErrors.NewInternalServerErrorWrap(
				err,
				fmt.Sprintf("[ProductServiceGrpcClient_GetProductById] error getting product with id: %s, code: %s", productId, st.Code()),
			)
		}
	}

	return res.GetProduct(), nil
}
