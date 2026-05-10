package mediatr

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	repositories2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	acceptOrderCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/accepting_order/v1/commands"
	acceptOrderDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/accepting_order/v1/dtos"
	createOrderCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/commands"
	createOrderDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/dtos"
	getOrderByIdDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_order_by_id/v1/dtos"
	getOrderByIdQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_order_by_id/v1/queries"
	getOrdersDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_orders/v1/dtos"
	getOrdersQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_orders/v1/queries"
	getUserOrdersDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_user_orders/v1/dtos"
	getUserOrdersQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_user_orders/v1/queries"
	submitOrderCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/submitting_order/v1/commands"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"

	"github.com/mehdihadeli/go-mediatr"
)

func ConfigOrdersMediator(
	logger logger.Logger,
	mongoOrderReadRepository repositories2.OrderMongoRepository,
	orderAggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) error {
	// https://stackoverflow.com/questions/72034479/how-to-implement-generic-interfaces
	err := mediatr.RegisterRequestHandler[*createOrderCommandV1.CreateOrder, *createOrderDtosV1.CreateOrderResponseDto](
		createOrderCommandV1.NewCreateOrderHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*submitOrderCommandV1.SubmitOrder, any](
		submitOrderCommandV1.NewSubmitOrderHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*acceptOrderCommandV1.AcceptOrder, *acceptOrderDtosV1.AcceptOrderResponseDto](
		acceptOrderCommandV1.NewAcceptOrderHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*acceptOrderCommandV1.StartDelivery, *acceptOrderDtosV1.StartDeliveryResponseDto](
		acceptOrderCommandV1.NewStartDeliveryHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*acceptOrderCommandV1.DeliverOrder, *acceptOrderDtosV1.DeliverOrderResponseDto](
		acceptOrderCommandV1.NewDeliverOrderHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*getOrderByIdQueryV1.GetOrderById, *getOrderByIdDtosV1.GetOrderByIdResponseDto](
		getOrderByIdQueryV1.NewGetOrderByIdHandler(logger, mongoOrderReadRepository, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*getOrdersQueryV1.GetOrders, *getOrdersDtosV1.GetOrdersResponseDto](
		getOrdersQueryV1.NewGetOrdersHandler(logger, mongoOrderReadRepository, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*getUserOrdersQueryV1.GetUserOrders, *getUserOrdersDtosV1.GetUserOrdersResponseDto](
		getUserOrdersQueryV1.NewGetUserOrdersHandler(logger, mongoOrderReadRepository, tracer),
	)
	if err != nil {
		return err
	}

	return nil
}
