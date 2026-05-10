package mediatr

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	repositories2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	createOrderCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/commands"
	createOrderDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/dtos"
	deliveryCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/commands"
	deliveryDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/dtos"
	getOrderByIdDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_order_by_id/v1/dtos"
	getOrderByIdQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_order_by_id/v1/queries"
	getOrdersDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_orders/v1/dtos"
	getOrdersQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_orders/v1/queries"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"

	"github.com/mehdihadeli/go-mediatr"
)

func ConfigOrdersMediator(
	logger logger.Logger,
	mongoOrderReadRepository repositories2.OrderMongoRepository,
	orderAggregateStore store.AggregateStore[*aggregate.Order],
	tracer tracing.AppTracer,
) error {
	err := mediatr.RegisterRequestHandler[*createOrderCommandV1.CreateOrder, *createOrderDtosV1.CreateOrderResponseDto](
		createOrderCommandV1.NewCreateOrderHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*deliveryCommandV1.SetPendingPickup, *deliveryDtosV1.DeliveryResponseDto](
		deliveryCommandV1.NewSetPendingPickupHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*deliveryCommandV1.AcceptOrder, *deliveryDtosV1.DeliveryResponseDto](
		deliveryCommandV1.NewAcceptOrderHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*deliveryCommandV1.StartDelivery, *deliveryDtosV1.DeliveryResponseDto](
		deliveryCommandV1.NewStartDeliveryHandler(logger, orderAggregateStore, tracer),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*deliveryCommandV1.DeliverOrder, *deliveryDtosV1.DeliveryResponseDto](
		deliveryCommandV1.NewDeliverOrderHandler(logger, orderAggregateStore, tracer),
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

	return nil
}
