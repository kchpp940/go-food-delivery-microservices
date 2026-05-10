package value_objects

import (
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
)

type OrderStatus string

const (
	OrderStatusUnknown     OrderStatus = ""
	OrderStatusPending     OrderStatus = "PENDING"
	OrderStatusPendingPick OrderStatus = "PENDING_PICKUP"
	OrderStatusAccepted    OrderStatus = "ACCEPTED"
	OrderStatusInDelivery  OrderStatus = "IN_DELIVERY"
	OrderStatusDelivered   OrderStatus = "DELIVERED"
	OrderStatusCanceled    OrderStatus = "CANCELED"
)

var validTransitions = map[OrderStatus][]OrderStatus{
	OrderStatusPending:     {OrderStatusPendingPick},
	OrderStatusPendingPick: {OrderStatusAccepted, OrderStatusCanceled},
	OrderStatusAccepted:    {OrderStatusInDelivery, OrderStatusCanceled},
	OrderStatusInDelivery:  {OrderStatusDelivered, OrderStatusCanceled},
	OrderStatusDelivered:   {},
	OrderStatusCanceled:    {},
}

func (s OrderStatus) String() string {
	return string(s)
}

func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusPending,
		OrderStatusPendingPick,
		OrderStatusAccepted,
		OrderStatusInDelivery,
		OrderStatusDelivered,
		OrderStatusCanceled:
		return true
	default:
		return false
	}
}

func (s OrderStatus) CanTransitionTo(target OrderStatus) bool {
	if transitions, ok := validTransitions[s]; ok {
		for _, t := range transitions {
			if t == target {
				return true
			}
		}
	}
	return false
}

func ValidateStatusTransition(current, target OrderStatus) error {
	if !current.IsValid() {
		return customErrors.NewDomainError(fmt.Sprintf("invalid current order status: %s", current))
	}

	if !target.IsValid() {
		return customErrors.NewDomainError(fmt.Sprintf("invalid target order status: %s", target))
	}

	if current == target {
		return customErrors.NewConflictError(fmt.Sprintf("order is already in %s status", target))
	}

	if !current.CanTransitionTo(target) {
		return customErrors.NewConflictError(
			fmt.Sprintf("invalid state transition: cannot transition from %s to %s", current, target),
		)
	}

	return nil
}
