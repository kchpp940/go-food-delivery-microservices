package params

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
)

type UserOrdersQueryParams struct {
	*utils.ListQuery
	AccountEmail  string
	Paid          bool
	Submitted     bool
	Completed     bool
	Canceled      bool
	CreatedAtFrom time.Time
	CreatedAtTo   time.Time
}

func NewUserOrdersQueryParams(
	listQuery *utils.ListQuery,
	accountEmail string,
	paid bool,
	submitted bool,
	completed bool,
	canceled bool,
	createdAtFrom time.Time,
	createdAtTo time.Time,
) *UserOrdersQueryParams {
	return &UserOrdersQueryParams{
		ListQuery:     listQuery,
		AccountEmail:  accountEmail,
		Paid:          paid,
		Submitted:     submitted,
		Completed:     completed,
		Canceled:      canceled,
		CreatedAtFrom: createdAtFrom,
		CreatedAtTo:   createdAtTo,
	}
}
