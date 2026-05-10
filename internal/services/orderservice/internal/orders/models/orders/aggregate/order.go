package aggregate

// https://www.eventstore.com/blog/what-is-event-sourcing

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/domain"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/models"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
	domainExceptions "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/exceptions/domain_exceptions"
	createOrderDomainEventsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/events/domain_events"
	deliveryDomainEventsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/events/domain_events"
	updateOrderDomainEventsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/updating_shopping_card/v1/events"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/value_objects"

	"github.com/goccy/go-json"
	uuid "github.com/satori/go.uuid"
)

type Order struct {
	*models.EventSourcedAggregateRoot
	shopItems       []*value_objects.ShopItem
	accountEmail    string
	deliveryAddress string
	cancelReason    string
	totalPrice      float64
	deliveredTime   time.Time
	paid            bool
	submitted       bool
	completed       bool
	canceled        bool
	paymentId       uuid.UUID
	createdAt       time.Time
	updatedAt       time.Time
	status          value_objects.OrderStatus
	riderId         uuid.UUID
	acceptedAt      time.Time
	startedAt       time.Time
	actualDeliveredAt time.Time
}

func (o *Order) NewEmptyAggregate() {
	// http://arch-stable.blogspot.com/2012/05/golang-call-inherited-constructor.html
	base := models.NewEventSourcedAggregateRoot(typeMapper.GetFullTypeName(o), o.When)
	o.EventSourcedAggregateRoot = base
}

func NewOrder(
	id uuid.UUID,
	shopItems []*value_objects.ShopItem,
	accountEmail, deliveryAddress string,
	deliveredTime time.Time,
	createdAt time.Time,
) (*Order, error) {
	order := &Order{}
	order.NewEmptyAggregate()
	order.SetId(id)

	if shopItems == nil || len(shopItems) == 0 {
		return nil, domainExceptions.NewOrderShopItemsRequiredError(
			"[Order_NewOrder] order items is required",
		)
	}

	itemsDto, err := mapper.Map[[]*dtosV1.ShopItemDto](shopItems)
	if err != nil {
		return nil, customErrors.NewDomainErrorWrap(
			err,
			"[Order_NewOrder.Map] error in the mapping []ShopItems to []ShopItemsDto",
		)
	}

	event, err := createOrderDomainEventsV1.NewOrderCreatedEventV1(
		id,
		itemsDto,
		accountEmail,
		deliveryAddress,
		deliveredTime,
		createdAt,
	)
	if err != nil {
		return nil, customErrors.NewDomainErrorWrap(
			err,
			"[Order_NewOrder.NewOrderCreatedEventV1] error in creating order created event",
		)
	}

	err = order.Apply(event, true)
	if err != nil {
		return nil, customErrors.NewDomainErrorWrap(
			err,
			"[Order_NewOrder.Apply] error in applying created event",
		)
	}

	return order, nil
}

func (o *Order) UpdateShoppingCard(shopItems []*value_objects.ShopItem) error {
	event, err := updateOrderDomainEventsV1.NewShoppingCartUpdatedV1(shopItems)
	if err != nil {
		return err
	}

	err = o.Apply(event, true)
	if err != nil {
		return err
	}

	return nil
}

func (o *Order) SetPendingPickup(pendingAt time.Time) error {
	if err := value_objects.ValidateStatusTransition(o.status, value_objects.OrderStatusPendingPick); err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_SetPendingPickup] invalid status transition",
		)
	}

	event, err := deliveryDomainEventsV1.NewOrderPendingPickupV1(o.Id(), pendingAt)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_SetPendingPickup.NewOrderPendingPickupV1] error in creating event",
		)
	}

	err = o.Apply(event, true)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_SetPendingPickup.Apply] error in applying event",
		)
	}

	return nil
}

func (o *Order) Accept(riderId uuid.UUID, acceptedAt time.Time) error {
	if err := value_objects.ValidateStatusTransition(o.status, value_objects.OrderStatusAccepted); err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_Accept] invalid status transition",
		)
	}

	event, err := deliveryDomainEventsV1.NewOrderAcceptedV1(o.Id(), riderId, acceptedAt)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_Accept.NewOrderAcceptedV1] error in creating event",
		)
	}

	err = o.Apply(event, true)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_Accept.Apply] error in applying event",
		)
	}

	return nil
}

func (o *Order) StartDelivery(riderId uuid.UUID, startedAt time.Time) error {
	if err := value_objects.ValidateStatusTransition(o.status, value_objects.OrderStatusInDelivery); err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_StartDelivery] invalid status transition",
		)
	}

	event, err := deliveryDomainEventsV1.NewOrderInDeliveryV1(o.Id(), riderId, startedAt)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_StartDelivery.NewOrderInDeliveryV1] error in creating event",
		)
	}

	err = o.Apply(event, true)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_StartDelivery.Apply] error in applying event",
		)
	}

	return nil
}

func (o *Order) Deliver(riderId uuid.UUID, deliveredAt time.Time) error {
	if err := value_objects.ValidateStatusTransition(o.status, value_objects.OrderStatusDelivered); err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_Deliver] invalid status transition",
		)
	}

	event, err := deliveryDomainEventsV1.NewOrderDeliveredV1(o.Id(), riderId, deliveredAt)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_Deliver.NewOrderDeliveredV1] error in creating event",
		)
	}

	err = o.Apply(event, true)
	if err != nil {
		return customErrors.NewDomainErrorWrap(
			err,
			"[Order_Deliver.Apply] error in applying event",
		)
	}

	return nil
}

func (o *Order) When(event domain.IDomainEvent) error {
	switch evt := event.(type) {

	case *createOrderDomainEventsV1.OrderCreatedV1:
		return o.onOrderCreated(evt)

	case *deliveryDomainEventsV1.OrderPendingPickupV1:
		return o.onOrderPendingPickup(evt)

	case *deliveryDomainEventsV1.OrderAcceptedV1:
		return o.onOrderAccepted(evt)

	case *deliveryDomainEventsV1.OrderInDeliveryV1:
		return o.onOrderInDelivery(evt)

	case *deliveryDomainEventsV1.OrderDeliveredV1:
		return o.onOrderDelivered(evt)

	default:
		return errors.InvalidEventTypeError
	}
}

func (o *Order) onOrderCreated(evt *createOrderDomainEventsV1.OrderCreatedV1) error {
	items, err := mapper.Map[[]*value_objects.ShopItem](evt.ShopItems)
	if err != nil {
		return err
	}

	o.accountEmail = evt.AccountEmail
	o.shopItems = items
	o.deliveryAddress = evt.DeliveryAddress
	o.deliveredTime = evt.DeliveredTime
	o.createdAt = evt.CreatedAt
	o.status = value_objects.OrderStatusPendingPick
	o.updatedAt = evt.CreatedAt
	o.SetId(evt.GetAggregateId())

	return nil
}

func (o *Order) onOrderPendingPickup(evt *deliveryDomainEventsV1.OrderPendingPickupV1) error {
	o.status = value_objects.OrderStatusPendingPick
	o.updatedAt = evt.PendingAt
	return nil
}

func (o *Order) onOrderAccepted(evt *deliveryDomainEventsV1.OrderAcceptedV1) error {
	o.status = value_objects.OrderStatusAccepted
	o.riderId = evt.RiderId
	o.acceptedAt = evt.AcceptedAt
	o.updatedAt = evt.AcceptedAt
	return nil
}

func (o *Order) onOrderInDelivery(evt *deliveryDomainEventsV1.OrderInDeliveryV1) error {
	o.status = value_objects.OrderStatusInDelivery
	o.startedAt = evt.StartedAt
	o.updatedAt = evt.StartedAt
	return nil
}

func (o *Order) onOrderDelivered(evt *deliveryDomainEventsV1.OrderDeliveredV1) error {
	o.status = value_objects.OrderStatusDelivered
	o.actualDeliveredAt = evt.DeliveredAt
	o.completed = true
	o.updatedAt = evt.DeliveredAt
	return nil
}

func (o *Order) ShopItems() []*value_objects.ShopItem {
	return o.shopItems
}

func (o *Order) PaymentId() uuid.UUID {
	return o.paymentId
}

func (o *Order) AccountEmail() string {
	return o.accountEmail
}

func (o *Order) DeliveryAddress() string {
	return o.deliveryAddress
}

func (o *Order) DeliveredTime() time.Time {
	return o.deliveredTime
}

func (o *Order) CreatedAt() time.Time {
	return o.createdAt
}

func (o *Order) TotalPrice() float64 {
	return getShopItemsTotalPrice(o.shopItems)
}

func (o *Order) Paid() bool {
	return o.paid
}

func (o *Order) Submitted() bool {
	return o.submitted
}

func (o *Order) Completed() bool {
	return o.completed
}

func (o *Order) Canceled() bool {
	return o.canceled
}

func (o *Order) CancelReason() string {
	return o.cancelReason
}

func (o *Order) Status() value_objects.OrderStatus {
	return o.status
}

func (o *Order) RiderId() uuid.UUID {
	return o.riderId
}

func (o *Order) AcceptedAt() time.Time {
	return o.acceptedAt
}

func (o *Order) StartedAt() time.Time {
	return o.startedAt
}

func (o *Order) ActualDeliveredAt() time.Time {
	return o.actualDeliveredAt
}

func (o *Order) UpdatedAt() time.Time {
	return o.updatedAt
}

func (o *Order) String() string {
	j, _ := json.Marshal(o)
	return string(j)
}

func getShopItemsTotalPrice(shopItems []*value_objects.ShopItem) float64 {
	var totalPrice float64 = 0
	for _, item := range shopItems {
		totalPrice += item.Price() * float64(item.Quantity())
	}

	return totalPrice
}
