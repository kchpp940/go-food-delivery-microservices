package contracts

import "context"

type ProductService interface {
	ValidateProductsAvailability(ctx context.Context, productIds []string) error
}
