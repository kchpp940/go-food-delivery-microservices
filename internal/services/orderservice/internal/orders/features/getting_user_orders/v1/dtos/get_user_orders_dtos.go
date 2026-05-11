package dtos

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
)

type GetUserOrdersRequestDto struct {
	*utils.ListQuery `query:"-"`
	AccountEmail     string    `query:"accountEmail" json:"accountEmail" validate:"required,email"`
	Paid             bool      `query:"paid" json:"paid"`
	Submitted        bool      `query:"submitted" json:"submitted"`
	Completed        bool      `query:"completed" json:"completed"`
	Canceled         bool      `query:"canceled" json:"canceled"`
	CreatedAtFrom    time.Time `query:"createdAtFrom" json:"createdAtFrom"`
	CreatedAtTo      time.Time `query:"createdAtTo" json:"createdAtTo"`
}

type GetUserOrdersResponseDto struct {
	Orders *utils.ListResult[*dtosV1.OrderReadDto] `json:"orders"`
}
