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
	OrderId     uuid.UUID `json:"orderId"     bson:"orderId,omitempty"`
	RiderId     uuid.UUID `json:"riderId"     bson:"riderId,omitempty"`
	AcceptedAt  time.Time `json:"acceptedAt"  bson:"acceptedAt,omitempty"`
}

func NewOrderAcceptedV1(orderId, riderId uuid.UUID, acceptedAt time.Time) (*OrderAcceptedV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	if riderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("riderId {%s} is invalid", riderId))
	}

	if acceptedAt.IsZero() {
		return nil, customErrors.NewDomainError("acceptedAt can't be zero")
	}

	eventData := &OrderAcceptedV1{
		OrderId:    orderId,
		RiderId:    riderId,
		AcceptedAt: acceptedAt,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}
