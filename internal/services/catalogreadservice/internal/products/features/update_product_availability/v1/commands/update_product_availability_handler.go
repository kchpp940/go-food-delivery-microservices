package commands

import (
	"context"
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/contracts/data"

	"github.com/mehdihadeli/go-mediatr"
)

type UpdateProductAvailabilityHandler struct {
	log             logger.Logger
	mongoRepository data.ProductRepository
	redisRepository data.ProductCacheRepository
	tracer          tracing.AppTracer
}

func NewUpdateProductAvailabilityHandler(
	log logger.Logger,
	mongoRepository data.ProductRepository,
	redisRepository data.ProductCacheRepository,
	tracer tracing.AppTracer,
) *UpdateProductAvailabilityHandler {
	return &UpdateProductAvailabilityHandler{
		log:             log,
		mongoRepository: mongoRepository,
		redisRepository: redisRepository,
		tracer:          tracer,
	}
}

func (c *UpdateProductAvailabilityHandler) Handle(
	ctx context.Context,
	command *UpdateProductAvailability,
) (*mediatr.Unit, error) {
	product, err := c.mongoRepository.GetProductByProductId(
		ctx,
		command.ProductId.String(),
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"error in fetching product with productId %s in the mongo repository",
				command.ProductId,
			),
		)
	}

	if product == nil {
		return nil, customErrors.NewNotFoundErrorWrap(
			err,
			fmt.Sprintf(
				"product with productId %s not found",
				command.ProductId,
			),
		)
	}

	product.IsAvailable = command.IsAvailable
	product.UpdatedAt = command.UpdatedAt

	_, err = c.mongoRepository.UpdateProduct(ctx, product)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in updating product availability in the mongo repository",
		)
	}

	err = c.redisRepository.PutProduct(ctx, product.Id, product)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in updating product availability in the redis repository",
		)
	}

	action := "restored"
	if !command.IsAvailable {
		action = "unlisted"
	}

	c.log.Infow(
		fmt.Sprintf(
			"product with id: {%s} %s",
			product.Id,
			action,
		),
		logger.Fields{"ProductId": command.ProductId, "Id": product.Id, "IsAvailable": command.IsAvailable},
	)

	return &mediatr.Unit{}, nil
}
