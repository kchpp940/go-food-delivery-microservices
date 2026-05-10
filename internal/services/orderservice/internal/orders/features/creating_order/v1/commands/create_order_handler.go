package createOrderCommandV1

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/value_objects"
	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"
)

type CreateOrderHandler struct {
	log              logger.Logger
	aggregateStore   store.AggregateStore[*aggregate.Order]
	tracer           tracing.AppTracer
	productsClient   productsService.ProductsServiceClient
}

func NewCreateOrderHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
	productsClient productsService.ProductsServiceClient,
) *CreateOrderHandler {
	return &CreateOrderHandler{
		log:            log,
		aggregateStore: aggregateStore,
		tracer:         tracer,
		productsClient: productsClient,
	}
}

func (c *CreateOrderHandler) Handle(
	ctx context.Context,
	command *CreateOrder,
) (*dtos.CreateOrderResponseDto, error) {
	var shopItems []*value_objects.ShopItem

	for _, item := range command.ShopItems {
		if item.ProductId == "" {
			return nil, customErrors.NewBadRequestError(
				"[CreateOrderHandler_Handle] productId is required",
			)
		}

		productRes, err := c.productsClient.GetProductById(ctx, &productsService.GetProductByIdReq{
			ProductId: item.ProductId,
		})
		if err != nil {
			return nil, customErrors.NewApplicationErrorWrap(
				err,
				fmt.Sprintf("[CreateOrderHandler_Handle.GetProductById] error in getting product with id: %s", item.ProductId),
			)
		}

		if productRes == nil || productRes.Product == nil {
			return nil, customErrors.NewNotFoundError(
				fmt.Sprintf("[CreateOrderHandler_Handle] product not found with id: %s", item.ProductId),
			)
		}

		product := productRes.Product

		if !product.GetIsAvailable() {
			return nil, customErrors.NewBadRequestError(
				fmt.Sprintf("[CreateOrderHandler_Handle] product is not available: %s", product.GetName()),
			)
		}

		shopItem := value_objects.CreateNewShopItem(
			product.GetProductId(),
			product.GetName(),
			product.GetDescription(),
			item.Quantity,
			product.GetPrice(),
			product.GetImageUrl(),
			product.GetShopId(),
			product.GetShopName(),
		)

		shopItems = append(shopItems, shopItem)
	}

	order, err := aggregate.NewOrder(
		command.OrderId,
		shopItems,
		command.AccountEmail,
		command.DeliveryAddress,
		command.DeliveryTime,
		command.CreatedAt,
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[CreateOrderHandler_Handle.NewOrder] error in creating new order",
		)
	}

	_, err = c.aggregateStore.Store(order, nil, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[CreateOrderHandler_Handle.Store] error in storing order aggregate",
		)
	}

	response := &dtos.CreateOrderResponseDto{OrderId: order.Id()}

	c.log.Infow(
		fmt.Sprintf("[CreateOrderHandler.Handle] order with id: {%s} created", command.OrderId),
		logger.Fields{"OrderId": command.OrderId},
	)

	return response, nil
}
