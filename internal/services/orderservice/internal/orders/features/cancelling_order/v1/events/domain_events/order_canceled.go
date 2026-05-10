package domainEvents

import (
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/domain"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"

	uuid "github.com/satori/go.uuid"
)

type OrderCanceledV1 struct {
	*domain.DomainEvent
	OrderId      uuid.UUID `json:"orderId" bson:"orderId,omitempty"`
	CancelReason string    `json:"cancelReason" bson:"cancelReason,omitempty"`
}

func NewOrderCanceledEventV1(orderId uuid.UUID, cancelReason string) (*OrderCanceledV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	eventData := &OrderCanceledV1{
		OrderId:      orderId,
		CancelReason: cancelReason,
	}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}
