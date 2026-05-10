package domainExceptions

import (
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"

	"emperror.dev/errors"
)

type productUnavailableError struct {
	customErrors.ConflictError
}

type ProductUnavailableError interface {
	customErrors.ConflictError
}

func NewProductUnavailableError(productId string) error {
	conflict := customErrors.NewConflictError(
		fmt.Sprintf("product with id %s is unavailable for purchase", productId),
	)
	customErr := customErrors.GetCustomError(conflict).(customErrors.ConflictError)
	br := &productUnavailableError{
		ConflictError: customErr,
	}

	return errors.WithStackIf(br)
}

func (i *productUnavailableError) isProductUnavailableError() bool {
	return true
}

func IsProductUnavailableError(err error) bool {
	var pe *productUnavailableError
	if errors.As(err, &pe) {
		return pe.isProductUnavailableError()
	}

	return false
}
