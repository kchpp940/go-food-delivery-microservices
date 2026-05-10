package dtos

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type DeliveryResponseDto struct {
	OrderId     uuid.UUID `json:"orderId"`
	Status      string    `json:"status"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
