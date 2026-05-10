package domainExceptions

import (
	"fmt"
	"testing"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	errorUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils/errorutils"

	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/assert"
)

func Test_Order_Shop_Items_Required_Error(t *testing.T) {
	err := NewOrderShopItemsRequiredError("order items required")
	assert.True(t, IsOrderShopItemsRequiredError(err))
	fmt.Println(errorUtils.ErrorsWithStack(err))
}

func Test_Order_Not_Found_Error(t *testing.T) {
	id := uuid.NewV4()
	err := NewOrderNotFoundError(id)
	assert.True(t, IsOrderNotFoundError(err))
	assert.True(t, customErrors.IsNotFoundError(err))
	fmt.Println(errorUtils.ErrorsWithStack(err))
}

func Test_Order_Not_Found_Error_With_Message(t *testing.T) {
	err := NewOrderNotFoundErrorWithMessage("custom not found message")
	assert.True(t, IsOrderNotFoundError(err))
	assert.True(t, customErrors.IsNotFoundError(err))
	fmt.Println(errorUtils.ErrorsWithStack(err))
}

func Test_Invalid_Delivery_Address_Error(t *testing.T) {
	t.Parallel()

	err := NewInvalidDeliveryAddressError("address is not valid")
	assert.True(t, IsInvalidDeliveryAddressError(err))
	fmt.Println(errorUtils.ErrorsWithStack(err))
}

func Test_Is_Not_Invalid_Delivery_Address_Error(
	t *testing.T,
) {
	t.Parallel()

	err := customErrors.NewBadRequestError("address is not valid")
	assert.False(t, IsInvalidDeliveryAddressError(err))
}

func Test_InvalidEmail_Address_Error(t *testing.T) {
	t.Parallel()

	err := NewInvalidEmailAddressError("email address is not valid")
	assert.True(t, IsInvalidEmailAddressError(err))
	fmt.Println(errorUtils.ErrorsWithStack(err))
}

func Test_Is_Not_InvalidEmail_Address_Error(t *testing.T) {
	t.Parallel()

	err := customErrors.NewBadRequestError("email address is not valid")
	assert.False(t, IsInvalidEmailAddressError(err))
}
