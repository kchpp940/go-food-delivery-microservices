package grpc

import (
	"context"
	"fmt"
	"time"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	attribute2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/attribute"
	utils2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
	createOrderCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/commands"
	createOrderDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/dtos"
	deliveryCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/commands"
	deliveryDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/delivery/v1/dtos"
	getOrderByIdDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_order_by_id/v1/dtos"
	getOrderByIdQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_order_by_id/v1/queries"
	getOrdersDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_orders/v1/dtos"
	getOrdersQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/getting_orders/v1/queries"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"
	grpcOrderService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto"

	"emperror.dev/errors"
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
	"go.opentelemetry.io/otel/attribute"
	api "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type OrderGrpcServiceServer struct {
	ordersMetrics *contracts.OrdersMetrics
	logger        logger.Logger
	validator     *validator.Validate
}

var grpcMetricsAttr = api.WithAttributes(
	attribute.Key("MetricsType").String("Grpc"),
)

func NewOrderGrpcService(
	logger logger.Logger,
	validator *validator.Validate,
	ordersMetrics *contracts.OrdersMetrics,
) *OrderGrpcServiceServer {
	return &OrderGrpcServiceServer{
		ordersMetrics: ordersMetrics,
		logger:        logger,
		validator:     validator,
	}
}

func (o OrderGrpcServiceServer) CreateOrder(
	ctx context.Context,
	req *grpcOrderService.CreateOrderReq,
) (*grpcOrderService.CreateOrderRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))
	o.ordersMetrics.CreateOrderGrpcRequests.Add(ctx, 1, grpcMetricsAttr)

	shopItemsDtos, err := mapper.Map[[]*dtosV1.ShopItemDto](req.GetShopItems())
	if err != nil {
		return nil, err
	}

	command, err := createOrderCommandV1.NewCreateOrder(
		shopItemsDtos,
		req.AccountEmail,
		req.DeliveryAddress,
		req.DeliveryTime.AsTime(),
	)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"[OrderGrpcServiceServer_CreateOrder.StructCtx] command validation failed",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_CreateOrder.StructCtx] err: %v", validationErr),
		)
		return nil, validationErr
	}

	result, err := mediatr.Send[*createOrderCommandV1.CreateOrder, *createOrderDtosV1.CreateOrderResponseDto](
		ctx,
		command,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[ProductGrpcServiceServer_CreateOrder.Send] error in sending CreateOrder",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[ProductGrpcServiceServer_CreateOrder.Send] id: {%s}, err: %v",
				command.OrderId,
				err,
			),
			logger.Fields{"Id": command.OrderId},
		)
		return nil, err
	}

	return &grpcOrderService.CreateOrderRes{OrderId: result.OrderId.String()}, nil
}

func (o OrderGrpcServiceServer) GetOrderByID(
	ctx context.Context,
	req *grpcOrderService.GetOrderByIDReq,
) (*grpcOrderService.GetOrderByIDRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))
	o.ordersMetrics.GetOrderByIdGrpcRequests.Add(ctx, 1, grpcMetricsAttr)

	orderIdUUID, err := uuid.FromString(req.Id)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.uuid.FromString] error in converting uuid",
		)
		o.logger.Errorf(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_GetOrderByID.uuid.FromString] err: %v",
				badRequestErr,
			),
		)
		return nil, badRequestErr
	}

	query, err := getOrderByIdQueryV1.NewGetOrderById(orderIdUUID)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.StructCtx] query validation failed",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_GetOrderByID.StructCtx] err: %v", validationErr),
		)
		return nil, validationErr
	}

	queryResult, err := mediatr.Send[*getOrderByIdQueryV1.GetOrderById, *getOrderByIdDtosV1.GetOrderByIdResponseDto](
		ctx,
		query,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.Send] error in sending GetOrderById",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_GetOrderByID.Send] id: {%s}, err: %v",
				query.Id,
				err,
			),
			logger.Fields{"Id": query.Id},
		)
		return nil, err
	}

	q := queryResult.Order
	order, err := mapper.Map[*grpcOrderService.OrderReadModel](q)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.Map] error in mapping order",
		)
		return nil, utils2.TraceStatusFromContext(ctx, err)
	}

	return &grpcOrderService.GetOrderByIDRes{Order: order}, nil
}

func (o OrderGrpcServiceServer) SubmitOrder(
	ctx context.Context,
	req *grpcOrderService.SubmitOrderReq,
) (*grpcOrderService.SubmitOrderRes, error) {
	return nil, nil
}

func (o OrderGrpcServiceServer) UpdateShoppingCart(
	ctx context.Context,
	req *grpcOrderService.UpdateShoppingCartReq,
) (*grpcOrderService.UpdateShoppingCartRes, error) {
	return nil, nil
}

func (o OrderGrpcServiceServer) GetOrders(
	ctx context.Context,
	req *grpcOrderService.GetOrdersReq,
) (*grpcOrderService.GetOrdersRes, error) {
	o.ordersMetrics.GetOrdersGrpcRequests.Add(ctx, 1, grpcMetricsAttr)
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	query := getOrdersQueryV1.NewGetOrders(
		&utils.ListQuery{Page: int(req.Page), Size: int(req.Size)},
	)

	queryResult, err := mediatr.Send[*getOrdersQueryV1.GetOrders, *getOrdersDtosV1.GetOrdersResponseDto](
		ctx,
		query,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrders.Send] error in sending GetOrders",
		)
		o.logger.Error(fmt.Sprintf("[OrderGrpcServiceServer_GetOrders.Send] err: {%v}", err))
		return nil, err
	}

	ordersResponse, err := mapper.Map[*grpcOrderService.GetOrdersRes](queryResult.Orders)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrders.Map] error in mapping orders",
		)
		return nil, err
	}

	return ordersResponse, nil
}

func (o OrderGrpcServiceServer) AcceptOrder(
	ctx context.Context,
	req *grpcOrderService.AcceptOrderReq,
) (*grpcOrderService.AcceptOrderRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_AcceptOrder.uuid.FromString] error in converting orderId",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_AcceptOrder.uuid.FromString] err: %v", badRequestErr),
		)
		return nil, badRequestErr
	}

	riderIdUUID, err := uuid.FromString(req.RiderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_AcceptOrder.uuid.FromString] error in converting riderId",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_AcceptOrder.uuid.FromString] err: %v", badRequestErr),
		)
		return nil, badRequestErr
	}

	command := deliveryCommandV1.NewAcceptOrder(orderIdUUID, riderIdUUID, time.Now())

	result, err := mediatr.Send[*deliveryCommandV1.AcceptOrder, *deliveryDtosV1.DeliveryResponseDto](
		ctx,
		command,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_AcceptOrder.Send] error in sending AcceptOrder",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_AcceptOrder.Send] id: {%s}, err: %v",
				command.OrderId,
				err,
			),
			logger.Fields{"Id": command.OrderId},
		)
		return nil, err
	}

	return &grpcOrderService.AcceptOrderRes{
		OrderId: result.OrderId.String(),
		Status:  result.Status,
	}, nil
}

func (o OrderGrpcServiceServer) StartDelivery(
	ctx context.Context,
	req *grpcOrderService.StartDeliveryReq,
) (*grpcOrderService.StartDeliveryRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_StartDelivery.uuid.FromString] error in converting orderId",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_StartDelivery.uuid.FromString] err: %v", badRequestErr),
		)
		return nil, badRequestErr
	}

	riderIdUUID, err := uuid.FromString(req.RiderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_StartDelivery.uuid.FromString] error in converting riderId",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_StartDelivery.uuid.FromString] err: %v", badRequestErr),
		)
		return nil, badRequestErr
	}

	command := deliveryCommandV1.NewStartDelivery(orderIdUUID, riderIdUUID, time.Now())

	result, err := mediatr.Send[*deliveryCommandV1.StartDelivery, *deliveryDtosV1.DeliveryResponseDto](
		ctx,
		command,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_StartDelivery.Send] error in sending StartDelivery",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_StartDelivery.Send] id: {%s}, err: %v",
				command.OrderId,
				err,
			),
			logger.Fields{"Id": command.OrderId},
		)
		return nil, err
	}

	return &grpcOrderService.StartDeliveryRes{
		OrderId: result.OrderId.String(),
		Status:  result.Status,
	}, nil
}

func (o OrderGrpcServiceServer) DeliverOrder(
	ctx context.Context,
	req *grpcOrderService.DeliverOrderReq,
) (*grpcOrderService.DeliverOrderRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_DeliverOrder.uuid.FromString] error in converting orderId",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_DeliverOrder.uuid.FromString] err: %v", badRequestErr),
		)
		return nil, badRequestErr
	}

	riderIdUUID, err := uuid.FromString(req.RiderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_DeliverOrder.uuid.FromString] error in converting riderId",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_DeliverOrder.uuid.FromString] err: %v", badRequestErr),
		)
		return nil, badRequestErr
	}

	command := deliveryCommandV1.NewDeliverOrder(orderIdUUID, riderIdUUID, time.Now())

	result, err := mediatr.Send[*deliveryCommandV1.DeliverOrder, *deliveryDtosV1.DeliveryResponseDto](
		ctx,
		command,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_DeliverOrder.Send] error in sending DeliverOrder",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_DeliverOrder.Send] id: {%s}, err: %v",
				command.OrderId,
				err,
			),
			logger.Fields{"Id": command.OrderId},
		)
		return nil, err
	}

	return &grpcOrderService.DeliverOrderRes{
		OrderId: result.OrderId.String(),
		Status:  result.Status,
	}, nil
}
