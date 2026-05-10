package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/models/stream_version"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	deliveryDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	valueObjects "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/value_objects"
)

type DeliverOrderHandler struct {
	log            logger.Logger
	aggregateStore store.AggregateStore[*aggregate.Order]
	tracer         tracing.AppTracer
}

func NewDeliverOrderHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) *DeliverOrderHandler {
	return &DeliverOrderHandler{
		log:            log,
		aggregateStore: aggregateStore,
		tracer:         tracer,
	}
}

func (c *DeliverOrderHandler) Handle(
	ctx context.Context,
	command *DeliverOrder,
) (*deliveryDtosV1.DeliveryResponseDto, error) {
	ctx, span := c.tracer.Start(ctx, "DeliverOrderHandler.Handle")
	defer span.End()

	if command.DeliveredAt.IsZero() {
		command.DeliveredAt = time.Now()
	}

	order, err := c.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[DeliverOrderHandler_Handle.Load] error in loading order aggregate",
		)
	}

	if order == nil {
		return nil, customErrors.NewNotFoundError(
			fmt.Sprintf("order with id %s not found", command.OrderId),
		)
	}

	err = order.Deliver(command.RiderId, command.DeliveredAt)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[DeliverOrderHandler_Handle.Deliver] error in delivering order",
		)
	}

	expectedVersion := expectedStreamVersion.FromInt64(order.OriginalVersion())
	_, err = c.aggregateStore.StoreWithVersion(order, nil, expectedVersion, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[DeliverOrderHandler_Handle.StoreWithVersion] error in storing order aggregate with optimistic concurrency",
		)
	}

	c.log.Infow(
		fmt.Sprintf("[DeliverOrderHandler.Handle] order with id: {%s} delivered by rider: {%s}", command.OrderId, command.RiderId),
		logger.Fields{"OrderId": command.OrderId, "RiderId": command.RiderId},
	)

	return &deliveryDtosV1.DeliveryResponseDto{
		OrderId:   order.Id(),
		Status:    string(valueObjects.OrderStatusDelivered),
		UpdatedAt: order.UpdatedAt(),
	}, nil
}
