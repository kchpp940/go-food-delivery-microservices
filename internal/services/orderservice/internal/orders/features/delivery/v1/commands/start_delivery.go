package commands

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type StartDelivery struct {
	OrderId   uuid.UUID `validate:"required"`
	RiderId   uuid.UUID `validate:"required"`
	StartedAt time.Time
}

func NewStartDelivery(orderId, riderId uuid.UUID, startedAt time.Time) *StartDelivery {
	return &StartDelivery{
		OrderId:   orderId,
		RiderId:   riderId,
		StartedAt: startedAt,
	}
}
