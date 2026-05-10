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

type DeleteProductCommand struct {
	log             logger.Logger
	mongoRepository data.ProductRepository
	redisRepository data.ProductCacheRepository
	tracer          tracing.AppTracer
}

func NewDeleteProductHandler(
	log logger.Logger,
	repository data.ProductRepository,
	redisRepository data.ProductCacheRepository,
	tracer tracing.AppTracer,
) *DeleteProductCommand {
	return &DeleteProductCommand{
		log:             log,
		mongoRepository: repository,
		redisRepository: redisRepository,
		tracer:          tracer,
	}
}

func (c *DeleteProductCommand) Handle(
	ctx context.Context,
	command *DeleteProduct,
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
		c.log.Infow(
			fmt.Sprintf(
				"product with productId %s not found, idempotent success, clearing productId cache",
				command.ProductId,
			),
			logger.Fields{"ProductId": command.ProductId},
		)
		if err = c.redisRepository.DeleteProduct(ctx, command.ProductId.String()); err != nil {
			return nil, customErrors.NewApplicationErrorWrap(
				err,
				fmt.Sprintf(
					"error in deleting product cache with productId %s",
					command.ProductId,
				),
			)
		}
		return &mediatr.Unit{}, nil
	}

	if err = c.redisRepository.DeleteProduct(ctx, product.Id); err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"error in deleting product cache with id %s",
				product.Id,
			),
		)
	}

	if err = c.redisRepository.DeleteProduct(ctx, product.ProductId); err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"error in deleting product cache with productId %s",
				product.ProductId,
			),
		)
	}

	if err := c.mongoRepository.DeleteProductByID(ctx, product.Id); err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in deleting product in the mongo repository",
		)
	}

	c.log.Infow(
		fmt.Sprintf(
			"product with id: {%s} deleted",
			product.Id,
		),
		logger.Fields{"ProductId": command.ProductId, "Id": product.Id},
	)

	return &mediatr.Unit{}, nil
}
