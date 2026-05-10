package domainEvents

import (
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/domain"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"

	uuid "github.com/satori/go.uuid"
)

type OrderInDeliveryV1 struct {
	*domain.DomainEvent
	OrderId    uuid.UUID `json:"orderId"    bson:"orderId,omitempty"`
	RiderId    uuid.UUID `json:"riderId"    bson:"riderId,omitempty"`
	StartedAt  time.Time `json:"startedAt"  bson:"startedAt,omitempty"`
}

func NewOrderInDeliveryV1(orderId, riderId uuid.UUID, startedAt time.Time) (*OrderInDeliveryV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	if riderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("riderId {%s} is invalid", riderId))
	}

	if startedAt.IsZero() {
		return nil, customErrors.NewDomainError("startedAt can't be zero")
	}

	eventData := &OrderInDeliveryV1{
		OrderId:   orderId,
		RiderId:   riderId,
		StartedAt: startedAt,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}
