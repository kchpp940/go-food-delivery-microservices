package commands

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type SetPendingPickup struct {
	OrderId   uuid.UUID `validate:"required"`
	PendingAt time.Time
}

func NewSetPendingPickup(orderId uuid.UUID, pendingAt time.Time) *SetPendingPickup {
	return &SetPendingPickup{
		OrderId:   orderId,
		PendingAt: pendingAt,
	}
}
