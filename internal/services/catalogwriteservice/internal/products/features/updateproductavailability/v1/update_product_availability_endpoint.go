package v1

import (
	"net/http"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/web/route"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1/fxparams"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/updateproductavailability/v1/dtos"

	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-mediatr"
)

type updateProductAvailabilityEndpoint struct {
	fxparams.ProductRouteParams
}

func NewUpdateProductAvailabilityEndpoint(
	params fxparams.ProductRouteParams,
) route.Endpoint {
	return &updateProductAvailabilityEndpoint{ProductRouteParams: params}
}

func (ep *updateProductAvailabilityEndpoint) MapEndpoint() {
	ep.ProductsGroup.PATCH("/:id/availability", ep.handler())
}

// UpdateProductAvailability
// @Tags Products
// @Summary Update product availability (unlist/restore)
// @Description Update product availability status - unlist or restore a product
// @Accept json
// @Produce json
// @Param UpdateProductAvailabilityRequestDto body dtos.UpdateProductAvailabilityRequestDto true "Product availability data"
// @Param id path string true "Product ID"
// @Success 204
// @Router /api/v1/products/{id}/availability [patch]
func (ep *updateProductAvailabilityEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		request := &dtos.UpdateProductAvailabilityRequestDto{}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"error in the binding request",
			)

			return badRequestErr
		}

		command, err := NewUpdateProductAvailabilityWithValidation(
			request.ProductID,
			request.IsAvailable,
		)
		if err != nil {
			return err
		}

		_, err = mediatr.Send[*UpdateProductAvailability, *mediatr.Unit](
			ctx,
			command,
		)
		if err != nil {
			return errors.WithMessage(
				err,
				"error in sending UpdateProductAvailability",
			)
		}

		return c.NoContent(http.StatusNoContent)
	}
}
