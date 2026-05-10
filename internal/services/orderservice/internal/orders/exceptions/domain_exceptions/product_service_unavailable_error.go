package domainExceptions

import (
	"net/http"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"

	"emperror.dev/errors"
)

type productServiceUnavailableError struct {
	customErrors.CustomError
}

type ProductServiceUnavailableError interface {
	customErrors.CustomError
	isProductServiceUnavailableError()
}

func NewProductServiceUnavailableError() error {
	message := "product service is unavailable, cannot validate product availability"
	serviceUnavailableErrMessage := errors.NewPlain("service unavailable")
	stackErr := errors.WrapIf(serviceUnavailableErrMessage, message)

	productServiceUnavailableErr := &productServiceUnavailableError{
		CustomError: customErrors.NewCustomError(stackErr, http.StatusServiceUnavailable, message),
	}

	return errors.WithStackIf(productServiceUnavailableErr)
}

func (i *productServiceUnavailableError) isProductServiceUnavailableError() {
}

func IsProductServiceUnavailableError(err error) bool {
	var productServiceUnavailableErr ProductServiceUnavailableError

	if _, ok := err.(ProductServiceUnavailableError); ok {
		return true
	}

	if errors.As(err, &productServiceUnavailableErr) {
		return true
	}

	return false
}
