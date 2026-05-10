package queries

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/params"

	"github.com/go-playground/validator"
)

type GetUserOrders struct {
	*utils.ListQuery `validate:"required"`
	AccountEmail     string    `validate:"required,email"`
	Paid             bool      `validate:"-"`
	Submitted        bool      `validate:"-"`
	Completed        bool      `validate:"-"`
	Canceled         bool      `validate:"-"`
	CreatedAtFrom    time.Time `validate:"-"`
	CreatedAtTo      time.Time `validate:"-"`
}

func NewGetUserOrders(
	listQuery *utils.ListQuery,
	accountEmail string,
	paid bool,
	submitted bool,
	completed bool,
	canceled bool,
	createdAtFrom time.Time,
	createdAtTo time.Time,
) (*GetUserOrders, error) {
	query := &GetUserOrders{
		ListQuery:     listQuery,
		AccountEmail:  accountEmail,
		Paid:          paid,
		Submitted:     submitted,
		Completed:     completed,
		Canceled:      canceled,
		CreatedAtFrom: createdAtFrom,
		CreatedAtTo:   createdAtTo,
	}

	if err := validator.New().Struct(query); err != nil {
		return nil, err
	}

	return query, nil
}

func (q *GetUserOrders) ToUserOrdersQueryParams() *params.UserOrdersQueryParams {
	return params.NewUserOrdersQueryParams(
		q.ListQuery,
		q.AccountEmail,
		q.Paid,
		q.Submitted,
		q.Completed,
		q.Canceled,
		q.CreatedAtFrom,
		q.CreatedAtTo,
	)
}
