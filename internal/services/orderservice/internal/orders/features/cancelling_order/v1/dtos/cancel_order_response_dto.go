package dtos

import uuid "github.com/satori/go.uuid"

type CancelOrderResponseDto struct {
	OrderId      uuid.UUID `json:"Id"`
	Canceled     bool      `json:"Canceled"`
	CancelReason string    `json:"CancelReason"`
}
