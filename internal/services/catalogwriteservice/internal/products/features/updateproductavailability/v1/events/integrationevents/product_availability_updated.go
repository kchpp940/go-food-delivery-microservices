package integrationevents

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/messaging/types"
	dto "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1"

	uuid "github.com/satori/go.uuid"
)

type ProductAvailabilityUpdatedV1 struct {
	*types.Message
	*dto.ProductDto
}

func NewProductAvailabilityUpdatedV1(productDto *dto.ProductDto) *ProductAvailabilityUpdatedV1 {
	return &ProductAvailabilityUpdatedV1{
		Message:    types.NewMessage(uuid.NewV4().String()),
		ProductDto: productDto,
	}
}
