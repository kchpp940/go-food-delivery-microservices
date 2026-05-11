package v1

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/cqrs"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"

	validation "github.com/go-ozzo/ozzo-validation"
	uuid "github.com/satori/go.uuid"
)

// https://echo.labstack.com/guide/request/
// https://github.com/go-playground/validator

type CreateProduct struct {
	cqrs.Command
	ProductID   uuid.UUID
	Name        string
	Description string
	Price       float64
	IsAvailable bool
	ImageUrl    string
	ShopId      uuid.UUID
	ShopName    string
	CreatedAt   time.Time
}

// NewCreateProduct Create a new product
func NewCreateProduct(
	name string,
	description string,
	price float64,
	opts ...CreateProductOption,
) *CreateProduct {
	command := &CreateProduct{
		Command:     cqrs.NewCommandByT[CreateProduct](),
		ProductID:   uuid.NewV4(),
		Name:        name,
		Description: description,
		Price:       price,
		IsAvailable: true,
		CreatedAt:   time.Now(),
	}

	for _, opt := range opts {
		opt(command)
	}

	return command
}

type CreateProductOption func(*CreateProduct)

func WithIsAvailable(isAvailable bool) CreateProductOption {
	return func(c *CreateProduct) {
		c.IsAvailable = isAvailable
	}
}

func WithImageUrl(imageUrl string) CreateProductOption {
	return func(c *CreateProduct) {
		c.ImageUrl = imageUrl
	}
}

func WithShopId(shopId uuid.UUID) CreateProductOption {
	return func(c *CreateProduct) {
		c.ShopId = shopId
	}
}

func WithShopName(shopName string) CreateProductOption {
	return func(c *CreateProduct) {
		c.ShopName = shopName
	}
}

// NewCreateProductWithValidation Create a new product with inline validation - for defensive programming and ensuring validation even without using middleware
func NewCreateProductWithValidation(
	name string,
	description string,
	price float64,
	opts ...CreateProductOption,
) (*CreateProduct, error) {
	command := NewCreateProduct(name, description, price, opts...)
	err := command.Validate()
	if err != nil {
		return nil, err
	}

	return command, nil
}

func (c *CreateProduct) isTxRequest() {
}

func (c *CreateProduct) Validate() error {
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
		validation.Field(
			&c.Price,
			validation.Required,
			validation.Min(0.0).Exclusive(),
		),
		validation.Field(&c.CreatedAt, validation.Required),
	)
	if err != nil {
		return customErrors.NewValidationErrorWrap(err, "validation error")
	}

	return nil
}
