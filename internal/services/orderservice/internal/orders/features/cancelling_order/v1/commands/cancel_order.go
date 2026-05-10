package cancelOrderCommandV1

import (
	validation "github.com/go-ozzo/ozzo-validation"
	uuid "github.com/satori/go.uuid"
)

type CancelOrder struct {
	OrderId      uuid.UUID
	CancelReason string
}

func NewCancelOrder(orderId uuid.UUID, cancelReason string) (*CancelOrder, error) {
	command := &CancelOrder{
		OrderId:      orderId,
		CancelReason: cancelReason,
	}

	err := command.Validate()
	if err != nil {
		return nil, err
	}

	return command, nil
}

func (c CancelOrder) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.OrderId, validation.Required),
	)
}
