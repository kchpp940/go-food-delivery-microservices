package domainEvents

import (
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/domain"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"

	uuid "github.com/satori/go.uuid"
)

type OrderDeliveredV1 struct {
	*domain.DomainEvent
	OrderId     uuid.UUID `json:"orderId"     bson:"orderId,omitempty"`
	RiderId     uuid.UUID `json:"riderId"     bson:"riderId,omitempty"`
	DeliveredAt time.Time `json:"deliveredAt" bson:"deliveredAt,omitempty"`
}

func NewOrderDeliveredV1(orderId, riderId uuid.UUID, deliveredAt time.Time) (*OrderDeliveredV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	if riderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("riderId {%s} is invalid", riderId))
	}

	if deliveredAt.IsZero() {
		return nil, customErrors.NewDomainError("deliveredAt can't be zero")
	}

	eventData := &OrderDeliveredV1{
		OrderId:     orderId,
		RiderId:     riderId,
		DeliveredAt: deliveredAt,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}
