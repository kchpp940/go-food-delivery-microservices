package cancelOrderCommandV1

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/cancelling_order/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
)

type CancelOrderHandler struct {
	log            logger.Logger
	aggregateStore store.AggregateStore[*aggregate.Order]
	tracer         tracing.AppTracer
}

func NewCancelOrderHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) *CancelOrderHandler {
	return &CancelOrderHandler{log: log, aggregateStore: aggregateStore, tracer: tracer}
}

func (c *CancelOrderHandler) Handle(
	ctx context.Context,
	command *CancelOrder,
) (*dtos.CancelOrderResponseDto, error) {
	order, err := c.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[CancelOrderHandler_Handle.Load] error in loading order aggregate",
		)
	}

	if order.Canceled() {
		c.log.Infow(
			fmt.Sprintf("[CancelOrderHandler.Handle] order with id: {%s} is already canceled, returning current state", command.OrderId),
			logger.Fields{"OrderId": command.OrderId},
		)
		return &dtos.CancelOrderResponseDto{
			OrderId:      order.Id(),
			Canceled:     true,
			CancelReason: order.CancelReason(),
		}, nil
	}

	err = order.CancelOrder(command.CancelReason)
	if err != nil {
		return nil, err
	}

	_, err = c.aggregateStore.Store(order, nil, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[CancelOrderHandler_Handle.Store] error in storing order aggregate",
		)
	}

	response := &dtos.CancelOrderResponseDto{
		OrderId:      order.Id(),
		Canceled:     true,
		CancelReason: order.CancelReason(),
	}

	c.log.Infow(
		fmt.Sprintf("[CancelOrderHandler.Handle] order with id: {%s} canceled", command.OrderId),
		logger.Fields{"OrderId": command.OrderId},
	)

	return response, nil
}
