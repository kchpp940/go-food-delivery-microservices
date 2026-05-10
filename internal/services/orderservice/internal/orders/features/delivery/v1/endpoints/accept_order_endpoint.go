package deliveryV1

import (
	"fmt"
	"net/http"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/web/route"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/params"
	deliveryCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/commands"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/dtos"

	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
)

type acceptOrderEndpoint struct {
	params.OrderRouteParams
}

func NewAcceptOrderEndpoint(params params.OrderRouteParams) route.Endpoint {
	return &acceptOrderEndpoint{OrderRouteParams: params}
}

func (ep *acceptOrderEndpoint) MapEndpoint() {
	ep.OrdersGroup.POST("/:id/accept", ep.handler())
}

// Accept Order
// @Tags Orders
// @Summary Accept order by rider
// @Description Accept order by rider
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Param AcceptOrderRequestDto body dtos.AcceptOrderRequestDto true "Rider data"
// @Success 200 {object} dtos.DeliveryResponseDto
// @Router /api/v1/orders/{id}/accept [post]
func (ep *acceptOrderEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		orderIdStr := c.Param("id")
		orderId, err := uuid.FromString(orderIdStr)
		if err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[acceptOrderEndpoint_handler.uuid.FromString] error in converting uuid",
			)
			return badRequestErr
		}

		request := &dtos.AcceptOrderRequestDto{}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[acceptOrderEndpoint_handler.Bind] error in the binding request",
			)
			ep.Logger.Errorf(
				fmt.Sprintf("[acceptOrderEndpoint_handler.Bind] err: %v", badRequestErr),
			)
			return badRequestErr
		}

		riderId, err := request.GetRiderId()
		if err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[acceptOrderEndpoint_handler.GetRiderId] error in converting riderId",
			)
			return badRequestErr
		}

		command := deliveryCommandV1.NewAcceptOrder(orderId, riderId, time.Now())

		result, err := mediatr.Send[*deliveryCommandV1.AcceptOrder, *dtos.DeliveryResponseDto](
			ctx,
			command,
		)
		if err != nil {
			err = errors.WithMessage(
				err,
				"[acceptOrderEndpoint_handler.Send] error in sending AcceptOrder",
			)
			ep.Logger.Errorw(
				fmt.Sprintf(
					"[acceptOrderEndpoint_handler.Send] id: {%s}, err: %v",
					command.OrderId,
					err,
				),
				logger.Fields{"Id": command.OrderId},
			)
			return err
		}

		return c.JSON(http.StatusOK, result)
	}
}
