package v1

import (
	"time"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"

	validation "github.com/go-ozzo/ozzo-validation"
	uuid "github.com/satori/go.uuid"
)

type UpdateProductAvailability struct {
	ProductID   uuid.UUID
	IsAvailable bool
	UpdatedAt   time.Time
}

func NewUpdateProductAvailability(
	productID uuid.UUID,
	isAvailable bool,
) *UpdateProductAvailability {
	command := &UpdateProductAvailability{
		ProductID:   productID,
		IsAvailable: isAvailable,
		UpdatedAt:   time.Now(),
	}

	return command
}

func NewUpdateProductAvailabilityWithValidation(
	productID uuid.UUID,
	isAvailable bool,
) (*UpdateProductAvailability, error) {
	command := NewUpdateProductAvailability(productID, isAvailable)
	err := command.Validate()

	return command, err
}

func (c *UpdateProductAvailability) isTxRequest() {
}

func (c *UpdateProductAvailability) Validate() error {
	err := validation.ValidateStruct(
		c,
		validation.Field(&c.ProductID, validation.Required),
		validation.Field(&c.UpdatedAt, validation.Required),
	)
	if err != nil {
		return customErrors.NewValidationErrorWrap(err, "validation error")
	}

	return nil
}
