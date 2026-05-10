package endpoints

import (
	"fmt"
	"net/http"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/web/route"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/params"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_user_orders/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_user_orders/v1/queries"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/auth"

	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-mediatr"
)

type getUserOrdersEndpoint struct {
	params.OrderRouteParams
}

func NewGetUserOrdersEndpoint(params params.OrderRouteParams) route.Endpoint {
	return &getUserOrdersEndpoint{OrderRouteParams: params}
}

func (ep *getUserOrdersEndpoint) MapEndpoint() {
	ep.OrdersGroup.GET("/history", ep.handler(), auth.AuthContextMiddleware())
}

// GetUserOrders
// @Tags Orders
// @Summary Get current user orders history
// @Description Get current user orders history with optional filters (user identity from auth context)
// @Accept json
// @Produce json
// @Param paid query boolean false "Paid status filter"
// @Param submitted query boolean false "Submitted status filter"
// @Param completed query boolean false "Completed status filter"
// @Param canceled query boolean false "Canceled status filter"
// @Param createdAtFrom query string false "Created at from (RFC3339 format)"
// @Param createdAtTo query string false "Created at to (RFC3339 format)"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Success 200 {object} dtos.GetUserOrdersResponseDto
// @Router /api/v1/orders/history [get]
func (ep *getUserOrdersEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		ep.OrdersMetrics.GetOrdersHttpRequests.Add(ctx, 1)

		listQuery, err := utils.GetListQueryFromCtx(c)
		if err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[getUserOrdersEndpoint_handler.GetListQueryFromCtx] error in getting data from query string",
			)
			ep.Logger.Errorf(
				fmt.Sprintf(
					"[getUserOrdersEndpoint_handler.GetListQueryFromCtx] err: %v",
					badRequestErr,
				),
			)
			return err
		}

		request := &dtos.GetUserOrdersRequestDto{ListQuery: listQuery}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[getUserOrdersEndpoint_handler.Bind] error in the binding request",
			)
			ep.Logger.Errorf(fmt.Sprintf("[getUserOrdersEndpoint_handler.Bind] err: %v", badRequestErr))
			return badRequestErr
		}

		if err := ep.Validator.Struct(request); err != nil {
			validationErr := customErrors.NewValidationErrorWrap(
				err,
				"[getUserOrdersEndpoint_handler.Validate] validation failed",
			)
			ep.Logger.Errorf(fmt.Sprintf("[getUserOrdersEndpoint_handler.Validate] err: %v", validationErr))
			return validationErr
		}

		query, err := queries.NewGetUserOrders(
			request.ListQuery,
			request.Paid,
			request.Submitted,
			request.Completed,
			request.Canceled,
			request.CreatedAtFrom,
			request.CreatedAtTo,
		)
		if err != nil {
			validationErr := customErrors.NewValidationErrorWrap(
				err,
				"[getUserOrdersEndpoint_handler.NewGetUserOrders] query validation failed",
			)
			ep.Logger.Errorf(fmt.Sprintf("[getUserOrdersEndpoint_handler.NewGetUserOrders] err: %v", validationErr))
			return validationErr
		}

		queryResult, err := mediatr.Send[*queries.GetUserOrders, *dtos.GetUserOrdersResponseDto](ctx, query)
		if err != nil {
			err = errors.WithMessage(
				err,
				"[getUserOrdersEndpoint_handler.Send] error in sending GetUserOrders",
			)
			ep.Logger.Error(fmt.Sprintf("[getUserOrdersEndpoint_handler.Send] err: {%v}", err))
			return err
		}

		return c.JSON(http.StatusOK, queryResult)
	}
}
