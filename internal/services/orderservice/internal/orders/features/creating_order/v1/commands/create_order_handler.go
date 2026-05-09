package createOrderCommandV1

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/value_objects"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"
)

type CreateOrderHandler struct {
	log logger.Logger
	// goland can't detect this generic type, but it is ok in vscode
	aggregateStore store.AggregateStore[*aggregate.Order]
	tracer         tracing.AppTracer
	productClient  contracts.ProductServiceClient
}

func NewCreateOrderHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
	productClient contracts.ProductServiceClient,
) *CreateOrderHandler {
	return &CreateOrderHandler{
		log:            log,
		aggregateStore: aggregateStore,
		tracer:         tracer,
		productClient:  productClient,
	}
}

func (c *CreateOrderHandler) Handle(
	ctx context.Context,
	command *CreateOrder,
) (*dtos.CreateOrderResponseDto, error) {
	shopItems, err := mapper.Map[[]*value_objects.ShopItem](command.ShopItems)
	if err != nil {
		return nil,
			customErrors.NewApplicationErrorWrap(
				err,
				"[CreateOrderHandler_Handle.Map] error in the mapping shopItems",
			)
	}

	for _, item := range shopItems {
		product, err := c.productClient.GetProductById(ctx, item.ProductId())
		if err != nil {
			c.log.Errorw(
				fmt.Sprintf("[CreateOrderHandler_Handle] failed to validate product with id: %s", item.ProductId()),
				logger.Fields{"error": err, "productId": item.ProductId()},
			)
			return nil, err
		}

		if product == nil {
			err := customErrors.NewNotFoundError(
				fmt.Sprintf("[CreateOrderHandler_Handle] product not found with id: %s", item.ProductId()),
			)
			c.log.Errorw(
				fmt.Sprintf("[CreateOrderHandler_Handle] product not found with id: %s", item.ProductId()),
				logger.Fields{"productId": item.ProductId()},
			)
			return nil, err
		}

		if item.Price() != product.Price {
			c.log.Errorw(
				fmt.Sprintf(
					"[CreateOrderHandler_Handle] price mismatch for product %s: expected %f, got %f",
					item.ProductId(),
					product.Price,
					item.Price(),
				),
				logger.Fields{
					"productId":    item.ProductId(),
					"expectedPrice": product.Price,
					"actualPrice":  item.Price(),
				},
			)
		}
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
		logger.Fields{"ProductId": command.OrderId},
	)

	return response, nil
}
