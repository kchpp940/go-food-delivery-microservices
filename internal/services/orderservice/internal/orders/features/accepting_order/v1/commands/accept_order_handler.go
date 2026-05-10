package commands

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/accepting_order/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
)

type AcceptOrderHandler struct {
	log            logger.Logger
	aggregateStore store.AggregateStore[*aggregate.Order]
	tracer         tracing.AppTracer
}

func NewAcceptOrderHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) *AcceptOrderHandler {
	return &AcceptOrderHandler{log: log, aggregateStore: aggregateStore, tracer: tracer}
}

func (h *AcceptOrderHandler) Handle(
	ctx context.Context,
	command *AcceptOrder,
) (*dtos.AcceptOrderResponseDto, error) {
	order, err := h.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[AcceptOrderHandler_Handle.Load] error in loading order aggregate",
		)
	}

	err = order.Accept()
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[AcceptOrderHandler_Handle.Accept] error in accepting order",
		)
	}

	_, err = h.aggregateStore.Store(order, nil, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[AcceptOrderHandler_Handle.Store] error in storing order aggregate",
		)
	}

	response := &dtos.AcceptOrderResponseDto{OrderId: order.Id()}

	h.log.Infow(
		fmt.Sprintf("[AcceptOrderHandler.Handle] order with id: {%s} accepted", command.OrderId),
		logger.Fields{"OrderId": command.OrderId},
	)

	return response, nil
}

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
	return &StartDeliveryHandler{log: log, aggregateStore: aggregateStore, tracer: tracer}
}

func (h *StartDeliveryHandler) Handle(
	ctx context.Context,
	command *StartDelivery,
) (*dtos.StartDeliveryResponseDto, error) {
	order, err := h.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[StartDeliveryHandler_Handle.Load] error in loading order aggregate",
		)
	}

	err = order.StartDelivery()
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[StartDeliveryHandler_Handle.StartDelivery] error in starting delivery",
		)
	}

	_, err = h.aggregateStore.Store(order, nil, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[StartDeliveryHandler_Handle.Store] error in storing order aggregate",
		)
	}

	response := &dtos.StartDeliveryResponseDto{OrderId: order.Id()}

	h.log.Infow(
		fmt.Sprintf("[StartDeliveryHandler.Handle] order with id: {%s} delivery started", command.OrderId),
		logger.Fields{"OrderId": command.OrderId},
	)

	return response, nil
}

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
	return &DeliverOrderHandler{log: log, aggregateStore: aggregateStore, tracer: tracer}
}

func (h *DeliverOrderHandler) Handle(
	ctx context.Context,
	command *DeliverOrder,
) (*dtos.DeliverOrderResponseDto, error) {
	order, err := h.aggregateStore.Load(ctx, command.OrderId)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[DeliverOrderHandler_Handle.Load] error in loading order aggregate",
		)
	}

	err = order.Deliver()
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[DeliverOrderHandler_Handle.Deliver] error in delivering order",
		)
	}

	_, err = h.aggregateStore.Store(order, nil, ctx)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[DeliverOrderHandler_Handle.Store] error in storing order aggregate",
		)
	}

	response := &dtos.DeliverOrderResponseDto{OrderId: order.Id()}

	h.log.Infow(
		fmt.Sprintf("[DeliverOrderHandler.Handle] order with id: {%s} delivered", command.OrderId),
		logger.Fields{"OrderId": command.OrderId},
	)

	return response, nil
}
