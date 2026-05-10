package domainEvents

import (
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/domain"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"

	uuid "github.com/satori/go.uuid"
)

type OrderAcceptedV1 struct {
	*domain.DomainEvent
	OrderId    uuid.UUID `json:"orderId" bson:"orderId,omitempty"`
	AcceptedAt time.Time `json:"acceptedAt" bson:"acceptedAt,omitempty"`
}

func NewOrderAcceptedV1(orderId uuid.UUID, acceptedAt time.Time) (*OrderAcceptedV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	if acceptedAt.IsZero() {
		return nil, customErrors.NewDomainError("acceptedAt can't be zero")
	}

	eventData := &OrderAcceptedV1{
		OrderId:    orderId,
		AcceptedAt: acceptedAt,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}

type DeliveryStartedV1 struct {
	*domain.DomainEvent
	OrderId           uuid.UUID `json:"orderId" bson:"orderId,omitempty"`
	DeliveryStartedAt time.Time `json:"deliveryStartedAt" bson:"deliveryStartedAt,omitempty"`
}

func NewDeliveryStartedV1(orderId uuid.UUID, deliveryStartedAt time.Time) (*DeliveryStartedV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	if deliveryStartedAt.IsZero() {
		return nil, customErrors.NewDomainError("deliveryStartedAt can't be zero")
	}

	eventData := &DeliveryStartedV1{
		OrderId:           orderId,
		DeliveryStartedAt: deliveryStartedAt,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}

type OrderDeliveredV1 struct {
	*domain.DomainEvent
	OrderId     uuid.UUID `json:"orderId" bson:"orderId,omitempty"`
	DeliveredAt time.Time `json:"deliveredAt" bson:"deliveredAt,omitempty"`
}

func NewOrderDeliveredV1(orderId uuid.UUID, deliveredAt time.Time) (*OrderDeliveredV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	if deliveredAt.IsZero() {
		return nil, customErrors.NewDomainError("deliveredAt can't be zero")
	}

	eventData := &OrderDeliveredV1{
		OrderId:     orderId,
		DeliveredAt: deliveredAt,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}
