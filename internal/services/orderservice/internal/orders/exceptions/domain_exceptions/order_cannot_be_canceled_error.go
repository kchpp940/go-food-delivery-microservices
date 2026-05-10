package domainExceptions

import (
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"

	"emperror.dev/errors"
)

type orderCannotBeCanceledError struct {
	customErrors.BadRequestError
}

type OrderCannotBeCanceledError interface {
	customErrors.BadRequestError
}

func NewOrderCannotBeCanceledError(orderId string, reason string) error {
	badRequest := customErrors.NewBadRequestError(
		fmt.Sprintf("order with id %s cannot be canceled: %s", orderId, reason),
	)
	customErr := customErrors.GetCustomError(badRequest).(customErrors.BadRequestError)
	br := &orderCannotBeCanceledError{
		BadRequestError: customErr,
	}

	return errors.WithStackIf(br)
}

func (i *orderCannotBeCanceledError) isOrderCannotBeCanceledError() bool {
	return true
}

func IsOrderCannotBeCanceledError(err error) bool {
	var os *orderCannotBeCanceledError
	if errors.As(err, &os) {
		return os.isOrderCannotBeCanceledError()
	}

	return false
}
