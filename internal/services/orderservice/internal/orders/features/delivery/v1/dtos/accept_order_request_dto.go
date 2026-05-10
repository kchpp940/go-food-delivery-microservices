package dtos

import uuid "github.com/satori/go.uuid"

type AcceptOrderRequestDto struct {
	RiderId string `json:"riderId" validate:"required"`
}

type StartDeliveryRequestDto struct {
	RiderId string `json:"riderId" validate:"required"`
}

type DeliverOrderRequestDto struct {
	RiderId string `json:"riderId" validate:"required"`
}

func (d *AcceptOrderRequestDto) GetRiderId() (uuid.UUID, error) {
	return uuid.FromString(d.RiderId)
}

func (d *StartDeliveryRequestDto) GetRiderId() (uuid.UUID, error) {
	return uuid.FromString(d.RiderId)
}

func (d *DeliverOrderRequestDto) GetRiderId() (uuid.UUID, error) {
	return uuid.FromString(d.RiderId)
}
