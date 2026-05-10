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

type startDeliveryEndpoint struct {
	params.OrderRouteParams
}

func NewStartDeliveryEndpoint(params params.OrderRouteParams) route.Endpoint {
	return &startDeliveryEndpoint{OrderRouteParams: params}
}

func (ep *startDeliveryEndpoint) MapEndpoint() {
	ep.OrdersGroup.POST("/:id/start-delivery", ep.handler())
}

// Start Delivery
// @Tags Orders
// @Summary Start delivery by rider
// @Description Start delivery by rider
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Param StartDeliveryRequestDto body dtos.StartDeliveryRequestDto true "Rider data"
// @Success 200 {object} dtos.DeliveryResponseDto
// @Router /api/v1/orders/{id}/start-delivery [post]
func (ep *startDeliveryEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		orderIdStr := c.Param("id")
		orderId, err := uuid.FromString(orderIdStr)
		if err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[startDeliveryEndpoint_handler.uuid.FromString] error in converting uuid",
			)
			return badRequestErr
		}

		request := &dtos.StartDeliveryRequestDto{}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[startDeliveryEndpoint_handler.Bind] error in the binding request",
			)
			ep.Logger.Errorf(
				fmt.Sprintf("[startDeliveryEndpoint_handler.Bind] err: %v", badRequestErr),
			)
			return badRequestErr
		}

		riderId, err := request.GetRiderId()
		if err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[startDeliveryEndpoint_handler.GetRiderId] error in converting riderId",
			)
			return badRequestErr
		}

		command := deliveryCommandV1.NewStartDelivery(orderId, riderId, time.Now())

		result, err := mediatr.Send[*deliveryCommandV1.StartDelivery, *dtos.DeliveryResponseDto](
			ctx,
			command,
		)
		if err != nil {
			err = errors.WithMessage(
				err,
				"[startDeliveryEndpoint_handler.Send] error in sending StartDelivery",
			)
			ep.Logger.Errorw(
				fmt.Sprintf(
					"[startDeliveryEndpoint_handler.Send] id: {%s}, err: %v",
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
