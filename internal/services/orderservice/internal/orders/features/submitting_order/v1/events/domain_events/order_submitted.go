package domainEvents

import (
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/domain"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"

	uuid "github.com/satori/go.uuid"
)

type OrderSubmittedV1 struct {
	*domain.DomainEvent
	OrderId uuid.UUID `json:"orderId" bson:"orderId,omitempty"`
}

func NewSubmitOrderV1(orderId uuid.UUID) (*OrderSubmittedV1, error) {
	if orderId == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderId))
	}

	eventData := &OrderSubmittedV1{OrderId: orderId}

	eventData.DomainEvent = domain.NewDomainEvent(typeMapper.GetTypeName(eventData))

	return eventData, nil
}
