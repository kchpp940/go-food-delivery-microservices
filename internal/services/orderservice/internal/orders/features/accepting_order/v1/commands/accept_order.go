package commands

import (
	uuid "github.com/satori/go.uuid"
)

type AcceptOrder struct {
	OrderId uuid.UUID `validate:"required"`
}

func NewAcceptOrder(orderId uuid.UUID) *AcceptOrder {
	return &AcceptOrder{OrderId: orderId}
}

type StartDelivery struct {
	OrderId uuid.UUID `validate:"required"`
}

func NewStartDelivery(orderId uuid.UUID) *StartDelivery {
	return &StartDelivery{OrderId: orderId}
}

type DeliverOrder struct {
	OrderId uuid.UUID `validate:"required"`
}

func NewDeliverOrder(orderId uuid.UUID) *DeliverOrder {
	return &DeliverOrder{OrderId: orderId}
}
