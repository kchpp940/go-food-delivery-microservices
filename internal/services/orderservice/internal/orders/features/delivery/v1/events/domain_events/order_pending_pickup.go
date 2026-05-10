package domainEvents

import (
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/domain"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"

	uuid "github.com/satori/go.uuid"
)

type OrderPendingPickupV1 struct {
	*domain.DomainEvent
	OrderId    uuid.UUID `json:"orderId"    bson:"orderId,omitempty"`
	PendingAt  time.Time `json:"pendingAt"  bson:"pendingAt,omitempty"`
}

func NewOrderPendingPickupV1(orderId uuid.UUID, pendingAt time.Time) (*OrderPendingPickupV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	if pendingAt.IsZero() {
		return nil, customErrors.NewDomainError("pendingAt can't be zero")
	}

	eventData := &OrderPendingPickupV1{
		OrderId:   orderId,
		PendingAt: pendingAt,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}
