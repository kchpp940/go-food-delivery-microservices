package contracts

import (
	"context"

	uuid "github.com/satori/go.uuid"
)

type ProductDto struct {
	ProductId   uuid.UUID
	Name        string
	Description string
	Price       float64
}

type ProductServiceClient interface {
	GetProductById(ctx context.Context, productId uuid.UUID) (*ProductDto, error)
}
