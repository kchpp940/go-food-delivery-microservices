package dtos

import "github.com/satori/go.uuid"

type UpdateProductAvailabilityRequestDto struct {
	ProductID   uuid.UUID `json:"-" param:"id"`
	IsAvailable bool      `json:"isAvailable"`
}
