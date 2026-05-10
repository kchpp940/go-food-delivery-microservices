package commands

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
)

type SubmitOrderHandler struct {
	log            logger.Logger
	aggregateStore store.AggregateStore[*aggregate.Order]
	tracer         tracing.AppTracer
}

func NewSubmitOrderHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) *SubmitOrderHandler {
	return &SubmitOrderHandler{log: log, aggregateStore: aggregateStore, tracer: tracer}
}

func (h *SubmitOrderHandler) Handle(
	ctx context.Context,
	command *SubmitOrder,
) (any, error) {
	order, err := h.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[SubmitOrderHandler_Handle.Load] error in loading order aggregate",
		)
	}

	err = order.Submit()
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[SubmitOrderHandler_Handle.Submit] error in submitting order",
		)
	}

	_, err = h.aggregateStore.Store(order, nil, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[SubmitOrderHandler_Handle.Store] error in storing order aggregate",
		)
	}

	h.log.Infow(
		fmt.Sprintf("[SubmitOrderHandler.Handle] order with id: {%s} submitted", command.OrderId),
		logger.Fields{"OrderId": command.OrderId},
	)

	return nil, nil
}
