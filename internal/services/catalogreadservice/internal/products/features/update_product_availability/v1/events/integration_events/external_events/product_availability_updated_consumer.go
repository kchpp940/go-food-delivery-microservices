package externalEvents

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/messaging/consumer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/messaging/types"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/update_product_availability/v1/commands"

	"emperror.dev/errors"
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
)

type productAvailabilityUpdatedConsumer struct {
	logger    logger.Logger
	validator *validator.Validate
	tracer    tracing.AppTracer
}

func NewProductAvailabilityUpdatedConsumer(
	logger logger.Logger,
	validator *validator.Validate,
	tracer tracing.AppTracer,
) consumer.ConsumerHandler {
	return &productAvailabilityUpdatedConsumer{
		logger:    logger,
		validator: validator,
		tracer:    tracer,
	}
}

func (c *productAvailabilityUpdatedConsumer) Handle(
	ctx context.Context,
	consumeContext types.MessageConsumeContext,
) error {
	message, ok := consumeContext.Message().(*ProductAvailabilityUpdatedV1)
	if !ok {
		return errors.New("error in casting message to ProductAvailabilityUpdatedV1")
	}

	ctx, span := c.tracer.Start(ctx, "productAvailabilityUpdatedConsumer.Handle")
	span.SetAttributes(attribute.Object("Message", consumeContext.Message()))
	defer span.End()

	productUUID, err := uuid.FromString(message.ProductId)
	if err != nil {
		c.logger.WarnMsg("uuid.FromString", err)
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[productAvailabilityUpdatedConsumer_Consume.uuid.FromString] error in the converting uuid",
		)
		c.logger.Errorf(
			fmt.Sprintf(
				"[productAvailabilityUpdatedConsumer_Consume.uuid.FromString] err: %v",
				utils.TraceErrStatusFromSpan(span, badRequestErr),
			),
		)
		return err
	}

	command, err := commands.NewUpdateProductAvailability(
		productUUID,
		message.IsAvailable,
	)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"[productAvailabilityUpdatedConsumer_Consume.NewValidationErrorWrap] command validation failed",
		)
		c.logger.Errorf(
			fmt.Sprintf(
				"[productAvailabilityUpdatedConsumer_Consume.StructCtx] err: {%v}",
				utils.TraceErrStatusFromSpan(span, validationErr),
			),
		)
		return err
	}

	_, err = mediatr.Send[*commands.UpdateProductAvailability, *mediatr.Unit](ctx, command)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[productAvailabilityUpdatedConsumer_Consume.Send] error in sending UpdateProductAvailability",
		)
		c.logger.Errorw(
			fmt.Sprintf(
				"[productAvailabilityUpdatedConsumer_Consume.Send] id: {%s}, err: {%v}",
				command.ProductId,
				utils.TraceErrStatusFromSpan(span, err),
			),
			logger.Fields{"Id": command.ProductId},
		)
		return err
	}

	return nil
}
