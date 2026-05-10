package projections

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/messaging/producer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/projection"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/models"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
	createOrderDomainEventsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/events/domain_events"
	createOrderIntegrationEventsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/events/integration_events"
	deliveryDomainEventsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/events/domain_events"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/read_models"
	valueObjects "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/value_objects"

	"emperror.dev/errors"
	attribute2 "go.opentelemetry.io/otel/attribute"
)

type mongoOrderProjection struct {
	mongoOrderRepository repositories.OrderMongoRepository
	rabbitmqProducer     producer.Producer
	logger               logger.Logger
	tracer               tracing.AppTracer
}

func NewMongoOrderProjection(
	mongoOrderRepository repositories.OrderMongoRepository,
	rabbitmqProducer producer.Producer,
	logger logger.Logger,
	tracer tracing.AppTracer,
) projection.IProjection {
	return &mongoOrderProjection{
		mongoOrderRepository: mongoOrderRepository,
		rabbitmqProducer:     rabbitmqProducer,
		logger:               logger,
		tracer:               tracer,
	}
}

func (m mongoOrderProjection) ProcessEvent(
	ctx context.Context,
	streamEvent *models.StreamEvent,
) error {
	switch evt := streamEvent.Event.(type) {
	case *createOrderDomainEventsV1.OrderCreatedV1:
		return m.onOrderCreated(ctx, evt)
	case *deliveryDomainEventsV1.OrderPendingPickupV1:
		return m.onOrderPendingPickup(ctx, evt)
	case *deliveryDomainEventsV1.OrderAcceptedV1:
		return m.onOrderAccepted(ctx, evt)
	case *deliveryDomainEventsV1.OrderInDeliveryV1:
		return m.onOrderInDelivery(ctx, evt)
	case *deliveryDomainEventsV1.OrderDeliveredV1:
		return m.onOrderDelivered(ctx, evt)
	}

	return nil
}

func (m *mongoOrderProjection) onOrderCreated(
	ctx context.Context,
	evt *createOrderDomainEventsV1.OrderCreatedV1,
) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderProjection.onOrderCreated")
	span.SetAttributes(attribute.Object("Event", evt))
	span.SetAttributes(attribute2.String("OrderId", evt.OrderId.String()))
	defer span.End()

	items, err := mapper.Map[[]*read_models.ShopItemReadModel](evt.ShopItems)
	if err != nil {
		return errors.WrapIf(
			err,
			"[mongoOrderProjection_onOrderCreated.Map] error in mapping shopItems",
		)
	}

	orderRead := read_models.NewOrderReadModel(
		evt.OrderId,
		items,
		evt.AccountEmail,
		evt.DeliveryAddress,
		evt.DeliveredTime,
	)
	orderRead.Status = string(valueObjects.OrderStatusPendingPick)
	orderRead.UpdatedAt = evt.CreatedAt

	_, err = m.mongoOrderRepository.CreateOrder(ctx, orderRead)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderCreated.CreateOrder] error in creating order with mongoOrderRepository",
			),
		)
	}

	orderReadDto, err := mapper.Map[*dtosV1.OrderReadDto](orderRead)
	if err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewApplicationErrorWrap(
				err,
				"[mongoOrderProjection_onOrderCreated.Map] error in mapping OrderReadDto",
			),
		)
	}

	orderCreatedEvent := createOrderIntegrationEventsV1.NewOrderCreatedV1(orderReadDto)

	err = m.rabbitmqProducer.PublishMessage(ctx, orderCreatedEvent, nil)
	if err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewApplicationErrorWrap(
				err,
				"[mongoOrderProjection_onOrderCreated.PublishMessage] error in publishing OrderCreated integration_events event",
			),
		)
	}

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderCreated] OrderCreated message with messageId `%s` published to the rabbitmq broker",
			orderCreatedEvent.MessageId,
		),
		logger.Fields{"MessageId": orderCreatedEvent.MessageId, "Id": orderCreatedEvent.OrderId},
	)

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderCreated] order with id '%s' created with status '%s'",
			orderCreatedEvent.Id,
			valueObjects.OrderStatusPending,
		),
		logger.Fields{"Id": orderRead.Id, "MessageId": orderCreatedEvent.MessageId, "Status": valueObjects.OrderStatusPending},
	)

	return nil
}

func (m *mongoOrderProjection) onOrderPendingPickup(
	ctx context.Context,
	evt *deliveryDomainEventsV1.OrderPendingPickupV1,
) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderProjection.onOrderPendingPickup")
	span.SetAttributes(attribute.Object("Event", evt))
	span.SetAttributes(attribute2.String("OrderId", evt.OrderId.String()))
	defer span.End()

	orderRead, err := m.mongoOrderRepository.GetOrderByOrderId(ctx, evt.OrderId)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderPendingPickup.GetOrderByOrderId] error in loading order",
			),
		)
	}

	if orderRead == nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewNotFoundError(
				fmt.Sprintf("order with id %s not found", evt.OrderId),
			),
		)
	}

	orderRead.Status = string(valueObjects.OrderStatusPendingPick)
	orderRead.UpdatedAt = evt.PendingAt

	_, err = m.mongoOrderRepository.UpdateOrder(ctx, orderRead)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderPendingPickup.UpdateOrder] error in updating order",
			),
		)
	}

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderPendingPickup] order with id '%s' updated to status '%s'",
			evt.OrderId,
			valueObjects.OrderStatusPendingPick,
		),
		logger.Fields{"OrderId": evt.OrderId, "Status": valueObjects.OrderStatusPendingPick},
	)

	return nil
}

func (m *mongoOrderProjection) onOrderAccepted(
	ctx context.Context,
	evt *deliveryDomainEventsV1.OrderAcceptedV1,
) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderProjection.onOrderAccepted")
	span.SetAttributes(attribute.Object("Event", evt))
	span.SetAttributes(attribute2.String("OrderId", evt.OrderId.String()))
	span.SetAttributes(attribute2.String("RiderId", evt.RiderId.String()))
	defer span.End()

	orderRead, err := m.mongoOrderRepository.GetOrderByOrderId(ctx, evt.OrderId)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderAccepted.GetOrderByOrderId] error in loading order",
			),
		)
	}

	if orderRead == nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewNotFoundError(
				fmt.Sprintf("order with id %s not found", evt.OrderId),
			),
		)
	}

	orderRead.Status = string(valueObjects.OrderStatusAccepted)
	orderRead.RiderId = evt.RiderId.String()
	orderRead.AcceptedAt = evt.AcceptedAt
	orderRead.UpdatedAt = evt.AcceptedAt

	_, err = m.mongoOrderRepository.UpdateOrder(ctx, orderRead)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderAccepted.UpdateOrder] error in updating order",
			),
		)
	}

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderAccepted] order with id '%s' accepted by rider '%s'",
			evt.OrderId,
			evt.RiderId,
		),
		logger.Fields{"OrderId": evt.OrderId, "RiderId": evt.RiderId, "Status": valueObjects.OrderStatusAccepted},
	)

	return nil
}

func (m *mongoOrderProjection) onOrderInDelivery(
	ctx context.Context,
	evt *deliveryDomainEventsV1.OrderInDeliveryV1,
) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderProjection.onOrderInDelivery")
	span.SetAttributes(attribute.Object("Event", evt))
	span.SetAttributes(attribute2.String("OrderId", evt.OrderId.String()))
	span.SetAttributes(attribute2.String("RiderId", evt.RiderId.String()))
	defer span.End()

	orderRead, err := m.mongoOrderRepository.GetOrderByOrderId(ctx, evt.OrderId)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderInDelivery.GetOrderByOrderId] error in loading order",
			),
		)
	}

	if orderRead == nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewNotFoundError(
				fmt.Sprintf("order with id %s not found", evt.OrderId),
			),
		)
	}

	orderRead.Status = string(valueObjects.OrderStatusInDelivery)
	orderRead.StartedAt = evt.StartedAt
	orderRead.UpdatedAt = evt.StartedAt

	_, err = m.mongoOrderRepository.UpdateOrder(ctx, orderRead)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderInDelivery.UpdateOrder] error in updating order",
			),
		)
	}

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderInDelivery] order with id '%s' in delivery by rider '%s'",
			evt.OrderId,
			evt.RiderId,
		),
		logger.Fields{"OrderId": evt.OrderId, "RiderId": evt.RiderId, "Status": valueObjects.OrderStatusInDelivery},
	)

	return nil
}

func (m *mongoOrderProjection) onOrderDelivered(
	ctx context.Context,
	evt *deliveryDomainEventsV1.OrderDeliveredV1,
) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderProjection.onOrderDelivered")
	span.SetAttributes(attribute.Object("Event", evt))
	span.SetAttributes(attribute2.String("OrderId", evt.OrderId.String()))
	span.SetAttributes(attribute2.String("RiderId", evt.RiderId.String()))
	defer span.End()

	orderRead, err := m.mongoOrderRepository.GetOrderByOrderId(ctx, evt.OrderId)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderDelivered.GetOrderByOrderId] error in loading order",
			),
		)
	}

	if orderRead == nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewNotFoundError(
				fmt.Sprintf("order with id %s not found", evt.OrderId),
			),
		)
	}

	orderRead.Status = string(valueObjects.OrderStatusDelivered)
	orderRead.ActualDeliveredAt = evt.DeliveredAt
	orderRead.Completed = true
	orderRead.UpdatedAt = evt.DeliveredAt

	_, err = m.mongoOrderRepository.UpdateOrder(ctx, orderRead)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderDelivered.UpdateOrder] error in updating order",
			),
		)
	}

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderDelivered] order with id '%s' delivered by rider '%s'",
			evt.OrderId,
			evt.RiderId,
		),
		logger.Fields{"OrderId": evt.OrderId, "RiderId": evt.RiderId, "Status": valueObjects.OrderStatusDelivered},
	)

	return nil
}
