package endpoints

import (
	"testing"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	problemDetails "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/problemdetails"
	domainExceptions "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/exceptions/domain_exceptions"

	"emperror.dev/errors"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/assert"
)

func Test_ErrorMapping_NotFound(t *testing.T) {
	originalErr := domainExceptions.NewOrderNotFoundError(uuid.NewV4())
	wrappedErr := errors.WithMessage(originalErr, "endpoint wrapper")

	assert.True(t, customErrors.IsNotFoundError(wrappedErr), "wrapped error should still be NotFoundError")

	problem := problemDetails.ParseError(wrappedErr)
	assert.NotNil(t, problem)
	assert.Equal(t, 404, problem.GetStatus(), "expected 404 status, got %d", problem.GetStatus())
}

func Test_ErrorMapping_InternalServer(t *testing.T) {
	dbErr := errors.New("connection refused")
	originalErr := customErrors.NewApplicationErrorWrap(dbErr, "database error")
	wrappedErr := errors.WithMessage(originalErr, "endpoint wrapper")

	assert.True(t, customErrors.IsApplicationError(wrappedErr, 500), "wrapped error should still be ApplicationError")
	assert.False(t, customErrors.IsNotFoundError(wrappedErr), "should not be NotFoundError")

	problem := problemDetails.ParseError(wrappedErr)
	assert.NotNil(t, problem)
	assert.Equal(t, 500, problem.GetStatus(), "expected 500 status, got %d", problem.GetStatus())
}
