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

type StartDeliveryHandler struct {
	log            logger.Logger
	aggregateStore store.AggregateStore[*aggregate.Order]
	tracer         tracing.AppTracer
}

func NewStartDeliveryHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) *StartDeliveryHandler {
	return &StartDeliveryHandler{
		log:            log,
		aggregateStore: aggregateStore,
		tracer:         tracer,
	}
}

func (c *StartDeliveryHandler) Handle(
	ctx context.Context,
	command *StartDelivery,
) (*deliveryDtosV1.DeliveryResponseDto, error) {
	ctx, span := c.tracer.Start(ctx, "StartDeliveryHandler.Handle")
	defer span.End()

	if command.StartedAt.IsZero() {
		command.StartedAt = time.Now()
	}

	order, err := c.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[StartDeliveryHandler_Handle.Load] error in loading order aggregate",
		)
	}

	if order == nil {
		return nil, customErrors.NewNotFoundError(
			fmt.Sprintf("order with id %s not found", command.OrderId),
		)
	}

	err = order.StartDelivery(command.RiderId, command.StartedAt)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[StartDeliveryHandler_Handle.StartDelivery] error in starting delivery",
		)
	}

	expectedVersion := expectedStreamVersion.FromInt64(order.OriginalVersion())
	_, err = c.aggregateStore.StoreWithVersion(order, nil, expectedVersion, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[StartDeliveryHandler_Handle.StoreWithVersion] error in storing order aggregate with optimistic concurrency",
		)
	}

	c.log.Infow(
		fmt.Sprintf("[StartDeliveryHandler.Handle] order with id: {%s} started delivery by rider: {%s}", command.OrderId, command.RiderId),
		logger.Fields{"OrderId": command.OrderId, "RiderId": command.RiderId},
	)

	return &deliveryDtosV1.DeliveryResponseDto{
		OrderId:   order.Id(),
		Status:    string(valueObjects.OrderStatusInDelivery),
		UpdatedAt: order.UpdatedAt(),
	}, nil
}
