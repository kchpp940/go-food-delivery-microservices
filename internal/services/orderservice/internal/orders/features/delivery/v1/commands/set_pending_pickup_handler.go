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

type SetPendingPickupHandler struct {
	log            logger.Logger
	aggregateStore store.AggregateStore[*aggregate.Order]
	tracer         tracing.AppTracer
}

func NewSetPendingPickupHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) *SetPendingPickupHandler {
	return &SetPendingPickupHandler{
		log:            log,
		aggregateStore: aggregateStore,
		tracer:         tracer,
	}
}

func (c *SetPendingPickupHandler) Handle(
	ctx context.Context,
	command *SetPendingPickup,
) (*deliveryDtosV1.DeliveryResponseDto, error) {
	ctx, span := c.tracer.Start(ctx, "SetPendingPickupHandler.Handle")
	defer span.End()

	if command.PendingAt.IsZero() {
		command.PendingAt = time.Now()
	}

	order, err := c.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[SetPendingPickupHandler_Handle.Load] error in loading order aggregate",
		)
	}

	if order == nil {
		return nil, customErrors.NewNotFoundError(
			fmt.Sprintf("order with id %s not found", command.OrderId),
		)
	}

	err = order.SetPendingPickup(command.PendingAt)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[SetPendingPickupHandler_Handle.SetPendingPickup] error in setting pending pickup",
		)
	}

	expectedVersion := expectedStreamVersion.FromInt64(order.OriginalVersion())
	_, err = c.aggregateStore.StoreWithVersion(order, nil, expectedVersion, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[SetPendingPickupHandler_Handle.StoreWithVersion] error in storing order aggregate with optimistic concurrency",
		)
	}

	c.log.Infow(
		fmt.Sprintf("[SetPendingPickupHandler.Handle] order with id: {%s} set to pending pickup", command.OrderId),
		logger.Fields{"OrderId": command.OrderId},
	)

	return &deliveryDtosV1.DeliveryResponseDto{
		OrderId:   order.Id(),
		Status:    string(valueObjects.OrderStatusPendingPick),
		UpdatedAt: order.UpdatedAt(),
	}, nil
}
