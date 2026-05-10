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

type deliverOrderEndpoint struct {
	params.OrderRouteParams
}

func NewDeliverOrderEndpoint(params params.OrderRouteParams) route.Endpoint {
	return &deliverOrderEndpoint{OrderRouteParams: params}
}

func (ep *deliverOrderEndpoint) MapEndpoint() {
	ep.OrdersGroup.POST("/:id/deliver", ep.handler())
}

// Deliver Order
// @Tags Orders
// @Summary Confirm order delivery
// @Description Confirm order delivery by rider
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Param DeliverOrderRequestDto body dtos.DeliverOrderRequestDto true "Rider data"
// @Success 200 {object} dtos.DeliveryResponseDto
// @Router /api/v1/orders/{id}/deliver [post]
func (ep *deliverOrderEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		orderIdStr := c.Param("id")
		orderId, err := uuid.FromString(orderIdStr)
		if err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[deliverOrderEndpoint_handler.uuid.FromString] error in converting uuid",
			)
			return badRequestErr
		}

		request := &dtos.DeliverOrderRequestDto{}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[deliverOrderEndpoint_handler.Bind] error in the binding request",
			)
			ep.Logger.Errorf(
				fmt.Sprintf("[deliverOrderEndpoint_handler.Bind] err: %v", badRequestErr),
			)
			return badRequestErr
		}

		riderId, err := request.GetRiderId()
		if err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[deliverOrderEndpoint_handler.GetRiderId] error in converting riderId",
			)
			return badRequestErr
		}

		command := deliveryCommandV1.NewDeliverOrder(orderId, riderId, time.Now())

		result, err := mediatr.Send[*deliveryCommandV1.DeliverOrder, *dtos.DeliveryResponseDto](
			ctx,
			command,
		)
		if err != nil {
			err = errors.WithMessage(
				err,
				"[deliverOrderEndpoint_handler.Send] error in sending DeliverOrder",
			)
			ep.Logger.Errorw(
				fmt.Sprintf(
					"[deliverOrderEndpoint_handler.Send] id: {%s}, err: %v",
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
