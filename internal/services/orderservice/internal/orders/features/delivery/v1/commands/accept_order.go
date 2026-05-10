package commands

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type AcceptOrder struct {
	OrderId    uuid.UUID `validate:"required"`
	RiderId    uuid.UUID `validate:"required"`
	AcceptedAt time.Time
}

func NewAcceptOrder(orderId, riderId uuid.UUID, acceptedAt time.Time) *AcceptOrder {
	return &AcceptOrder{
		OrderId:    orderId,
		RiderId:    riderId,
		AcceptedAt: acceptedAt,
	}
}
