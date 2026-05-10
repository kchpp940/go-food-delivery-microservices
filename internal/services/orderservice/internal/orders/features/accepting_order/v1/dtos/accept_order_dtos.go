package dtos

import (
	uuid "github.com/satori/go.uuid"
)

type AcceptOrderResponseDto struct {
	OrderId uuid.UUID `json:"orderId"`
}

type StartDeliveryResponseDto struct {
	OrderId uuid.UUID `json:"orderId"`
}

type DeliverOrderResponseDto struct {
	OrderId uuid.UUID `json:"orderId"`
}
