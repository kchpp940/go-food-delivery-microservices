package v1

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/cqrs"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/postgresgorm/gormdbcontext"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	dto "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1/fxparams"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/updateproductavailability/v1/events/integrationevents"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/models"

	"github.com/mehdihadeli/go-mediatr"
)

type updateProductAvailabilityHandler struct {
	fxparams.ProductHandlerParams
	cqrs.HandlerRegisterer
}

func NewUpdateProductAvailabilityHandler(
	params fxparams.ProductHandlerParams,
) cqrs.RequestHandlerWithRegisterer[*UpdateProductAvailability, *mediatr.Unit] {
	return &updateProductAvailabilityHandler{
		ProductHandlerParams: params,
	}
}

func (c *updateProductAvailabilityHandler) RegisterHandler() error {
	return mediatr.RegisterRequestHandler[*UpdateProductAvailability, *mediatr.Unit](
		c,
	)
}

func (c *updateProductAvailabilityHandler) isTxRequest() {
}

func (c *updateProductAvailabilityHandler) Handle(
	ctx context.Context,
	command *UpdateProductAvailability,
) (*mediatr.Unit, error) {
	product, err := gormdbcontext.FindModelByID[*datamodels.ProductDataModel, *models.Product](
		ctx,
		c.CatalogsDBContext,
		command.ProductID,
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrapWithCode(
			err,
			http.StatusNotFound,
			fmt.Sprintf(
				"product with id `%s` not found",
				command.ProductID,
			),
		)
	}

	product.IsAvailable = command.IsAvailable
	product.UpdatedAt = command.UpdatedAt

	updatedProduct, err := gormdbcontext.UpdateModel[*datamodels.ProductDataModel, *models.Product](
		ctx,
		c.CatalogsDBContext,
		product,
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in updating product availability in the repository",
		)
	}

	productDto, err := mapper.Map[*dto.ProductDto](updatedProduct)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in the mapping ProductDto",
		)
	}

	productAvailabilityUpdated := integrationevents.NewProductAvailabilityUpdatedV1(productDto)

	err = c.RabbitmqProducer.PublishMessage(ctx, productAvailabilityUpdated, nil)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in publishing 'ProductAvailabilityUpdated' message",
		)
	}

	action := "restored"
	if !command.IsAvailable {
		action = "unlisted"
	}

	c.Log.Infow(
		fmt.Sprintf(
			"product with id '%s' %s",
			command.ProductID,
			action,
		),
		logger.Fields{"Id": command.ProductID, "IsAvailable": command.IsAvailable},
	)

	c.Log.Infow(
		fmt.Sprintf(
			"ProductAvailabilityUpdated message with messageId `%s` published to the rabbitmq broker",
			productAvailabilityUpdated.MessageId,
		),
		logger.Fields{"MessageId": productAvailabilityUpdated.MessageId},
	)

	return &mediatr.Unit{}, err
}
