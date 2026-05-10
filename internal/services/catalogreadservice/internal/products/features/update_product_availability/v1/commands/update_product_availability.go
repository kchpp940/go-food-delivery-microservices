package commands

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	uuid "github.com/satori/go.uuid"
)

type UpdateProductAvailability struct {
	ProductId   uuid.UUID
	IsAvailable bool
	UpdatedAt   time.Time
}

func NewUpdateProductAvailability(productId uuid.UUID, isAvailable bool) (*UpdateProductAvailability, error) {
	product := &UpdateProductAvailability{
		ProductId:   productId,
		IsAvailable: isAvailable,
		UpdatedAt:   time.Now(),
	}
	if err := product.Validate(); err != nil {
		return nil, err
	}
	return product, nil
}

func (p *UpdateProductAvailability) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.ProductId, validation.Required, is.UUIDv4),
		validation.Field(&p.UpdatedAt, validation.Required),
	)
}
