package v1

import (
	"time"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"

	validation "github.com/go-ozzo/ozzo-validation"
	uuid "github.com/satori/go.uuid"
)

type UpdateProduct struct {
	ProductID   uuid.UUID
	Name        string
	Description string
	Price       float64
	IsAvailable bool
	ImageUrl    string
	ShopId      uuid.UUID
	ShopName    string
	UpdatedAt   time.Time
}

func NewUpdateProduct(
	productID uuid.UUID,
	name string,
	description string,
	price float64,
	opts ...UpdateProductOption,
) *UpdateProduct {
	command := &UpdateProduct{
		ProductID:   productID,
		Name:        name,
		Description: description,
		Price:       price,
		IsAvailable: true,
		UpdatedAt:   time.Now(),
	}

	for _, opt := range opts {
		opt(command)
	}

	return command
}

type UpdateProductOption func(*UpdateProduct)

func WithUpdateIsAvailable(isAvailable bool) UpdateProductOption {
	return func(c *UpdateProduct) {
		c.IsAvailable = isAvailable
	}
}

func WithUpdateImageUrl(imageUrl string) UpdateProductOption {
	return func(c *UpdateProduct) {
		c.ImageUrl = imageUrl
	}
}

func WithUpdateShopId(shopId uuid.UUID) UpdateProductOption {
	return func(c *UpdateProduct) {
		c.ShopId = shopId
	}
}

func WithUpdateShopName(shopName string) UpdateProductOption {
	return func(c *UpdateProduct) {
		c.ShopName = shopName
	}
}

func NewUpdateProductWithValidation(
	productID uuid.UUID,
	name string,
	description string,
	price float64,
	opts ...UpdateProductOption,
) (*UpdateProduct, error) {
	command := NewUpdateProduct(productID, name, description, price, opts...)
	err := command.Validate()
	if err != nil {
		return nil, err
	}

	return command, nil
}

// IsTxRequest for enabling transactions on the mediatr pipeline
func (c *UpdateProduct) isTxRequest() {
}

func (c *UpdateProduct) Validate() error {
	err := validation.ValidateStruct(
		c,
		validation.Field(&c.ProductID, validation.Required),
		validation.Field(
			&c.Name,
			validation.Required,
			validation.Length(0, 255),
		),
		validation.Field(
			&c.Description,
			validation.Required,
			validation.Length(0, 5000),
		),
		validation.Field(&c.Price, validation.Required, validation.Min(0.0)),
		validation.Field(&c.UpdatedAt, validation.Required),
	)
	if err != nil {
		return customErrors.NewValidationErrorWrap(err, "validation error")
	}

	return nil
}
