package commands

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type DeliverOrder struct {
	OrderId     uuid.UUID `validate:"required"`
	RiderId     uuid.UUID `validate:"required"`
	DeliveredAt time.Time
}

func NewDeliverOrder(orderId, riderId uuid.UUID, deliveredAt time.Time) *DeliverOrder {
	return &DeliverOrder{
		OrderId:     orderId,
		RiderId:     riderId,
		DeliveredAt: deliveredAt,
	}
}
