package queries

import (
	"context"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_user_orders/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/auth"
)

type GetUserOrdersHandler struct {
	log                      logger.Logger
	mongoOrderReadRepository repositories.OrderMongoRepository
	tracer                   tracing.AppTracer
}

func NewGetUserOrdersHandler(
	log logger.Logger,
	mongoOrderReadRepository repositories.OrderMongoRepository,
	tracer tracing.AppTracer,
) *GetUserOrdersHandler {
	return &GetUserOrdersHandler{
		log:                      log,
		mongoOrderReadRepository: mongoOrderReadRepository,
		tracer:                   tracer,
	}
}

func (h *GetUserOrdersHandler) Handle(
	ctx context.Context,
	query *GetUserOrders,
) (*dtos.GetUserOrdersResponseDto, error) {
	identity, err := auth.UserIdentityFromContext(ctx)
	if err != nil {
		return nil, err
	}

	queryParams := query.ToUserOrdersQueryParams(identity.AccountEmail)

	orders, err := h.mongoOrderReadRepository.GetUserOrders(ctx, queryParams)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[GetUserOrdersHandler_Handle.GetUserOrders] error in getting user orders in the repository",
		)
	}

	listResultDto, err := utils.ListResultToListResultDto[*dtosV1.OrderReadDto](orders)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[GetUserOrdersHandler_Handle.ListResultToListResultDto] error in the mapping ListResultToListResultDto",
		)
	}

	h.log.Infow(
		"[GetUserOrdersHandler.Handle] user orders fetched",
		logger.Fields{"AccountEmail": identity.AccountEmail, "Count": listResultDto.TotalItems},
	)

	return &dtos.GetUserOrdersResponseDto{Orders: listResultDto}, nil
}
