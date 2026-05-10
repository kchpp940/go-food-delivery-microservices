package grpc

import (
	"context"
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/auth"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	attribute2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/attribute"
	utils2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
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
	updateShoppingCardCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/updating_shopping_card/v1/commands"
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
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))
	o.ordersMetrics.SubmitOrderGrpcRequests.Add(ctx, 1, grpcMetricsAttr)

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_SubmitOrder.uuid.FromString] error in converting uuid",
		)
		o.logger.Errorf(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_SubmitOrder.uuid.FromString] err: %v",
				badRequestErr,
			),
		)
		return nil, badRequestErr
	}

	command := submitOrderCommandV1.NewSubmitOrder(orderIdUUID)

	_, err = mediatr.Send[*submitOrderCommandV1.SubmitOrder, any](ctx, command)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_SubmitOrder.Send] error in sending SubmitOrder",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_SubmitOrder.Send] id: {%s}, err: %v",
				orderIdUUID,
				err,
			),
			logger.Fields{"Id": orderIdUUID},
		)
		return nil, err
	}

	return &grpcOrderService.SubmitOrderRes{OrderId: req.OrderId}, nil
}

func (o OrderGrpcServiceServer) UpdateShoppingCart(
	ctx context.Context,
	req *grpcOrderService.UpdateShoppingCartReq,
) (*grpcOrderService.UpdateShoppingCartRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))
	o.ordersMetrics.UpdateShoppingCartGrpcRequests.Add(ctx, 1, grpcMetricsAttr)

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_UpdateShoppingCart.uuid.FromString] error in converting uuid",
		)
		o.logger.Errorf(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_UpdateShoppingCart.uuid.FromString] err: %v",
				badRequestErr,
			),
		)
		return nil, badRequestErr
	}

	shopItemsDtos, err := mapper.Map[[]*dtosV1.ShopItemDto](req.GetShopItems())
	if err != nil {
		return nil, err
	}

	command := updateShoppingCardCommandV1.NewUpdateShoppingCart(orderIdUUID, shopItemsDtos)

	_, err = mediatr.Send[*updateShoppingCardCommandV1.UpdateShoppingCart, any](ctx, command)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_UpdateShoppingCart.Send] error in sending UpdateShoppingCart",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_UpdateShoppingCart.Send] id: {%s}, err: %v",
				orderIdUUID,
				err,
			),
			logger.Fields{"Id": orderIdUUID},
		)
		return nil, err
	}

	return &grpcOrderService.UpdateShoppingCartRes{}, nil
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

func (o OrderGrpcServiceServer) GetUserOrders(
	ctx context.Context,
	req *grpcOrderService.GetUserOrdersReq,
) (*grpcOrderService.GetUserOrdersRes, error) {
	o.ordersMetrics.GetOrdersGrpcRequests.Add(ctx, 1, grpcMetricsAttr)
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	accountEmail, err := auth.GetUserEmailFromContext(ctx)
	if err != nil {
		return nil, err
	}

	query, err := getUserOrdersQueryV1.NewGetUserOrders(
		&utils.ListQuery{Page: int(req.Page), Size: int(req.Size)},
		accountEmail,
		req.Paid,
		req.Submitted,
		req.Completed,
		req.Canceled,
		time.Time{},
		time.Time{},
	)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"[OrderGrpcServiceServer_GetUserOrders.NewGetUserOrders] query validation failed",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_GetUserOrders.NewGetUserOrders] err: %v", validationErr),
		)
		return nil, validationErr
	}

	queryResult, err := mediatr.Send[*getUserOrdersQueryV1.GetUserOrders, *getUserOrdersDtosV1.GetUserOrdersResponseDto](
		ctx,
		query,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetUserOrders.Send] error in sending GetUserOrders",
		)
		o.logger.Error(fmt.Sprintf("[OrderGrpcServiceServer_GetUserOrders.Send] err: {%v}", err))
		return nil, err
	}

	ordersResponse, err := mapper.Map[*grpcOrderService.GetUserOrdersRes](queryResult.Orders)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetUserOrders.Map] error in mapping orders",
		)
		return nil, err
	}

	return ordersResponse, nil
}

func (o OrderGrpcServiceServer) AcceptOrder(
	ctx context.Context,
	req *grpcOrderService.AcceptOrderReq,
) (*grpcOrderService.AcceptOrderRes, error) {
	o.ordersMetrics.UpdateShoppingCartGrpcRequests.Add(ctx, 1, grpcMetricsAttr)
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_AcceptOrder.uuid.FromString] error in converting uuid",
		)
		o.logger.Errorf(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_AcceptOrder.uuid.FromString] err: %v",
				badRequestErr,
			),
		)
		return nil, badRequestErr
	}

	command := acceptOrderCommandV1.NewAcceptOrder(orderIdUUID)

	result, err := mediatr.Send[*acceptOrderCommandV1.AcceptOrder, *acceptOrderDtosV1.AcceptOrderResponseDto](ctx, command)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_AcceptOrder.Send] error in sending AcceptOrder",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_AcceptOrder.Send] id: {%s}, err: %v",
				orderIdUUID,
				err,
			),
			logger.Fields{"Id": orderIdUUID},
		)
		return nil, err
	}

	return &grpcOrderService.AcceptOrderRes{OrderId: result.OrderId.String()}, nil
}

func (o OrderGrpcServiceServer) StartDelivery(
	ctx context.Context,
	req *grpcOrderService.StartDeliveryReq,
) (*grpcOrderService.StartDeliveryRes, error) {
	o.ordersMetrics.UpdateShoppingCartGrpcRequests.Add(ctx, 1, grpcMetricsAttr)
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_StartDelivery.uuid.FromString] error in converting uuid",
		)
		o.logger.Errorf(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_StartDelivery.uuid.FromString] err: %v",
				badRequestErr,
			),
		)
		return nil, badRequestErr
	}

	command := acceptOrderCommandV1.NewStartDelivery(orderIdUUID)

	result, err := mediatr.Send[*acceptOrderCommandV1.StartDelivery, *acceptOrderDtosV1.StartDeliveryResponseDto](ctx, command)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_StartDelivery.Send] error in sending StartDelivery",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_StartDelivery.Send] id: {%s}, err: %v",
				orderIdUUID,
				err,
			),
			logger.Fields{"Id": orderIdUUID},
		)
		return nil, err
	}

	return &grpcOrderService.StartDeliveryRes{OrderId: result.OrderId.String()}, nil
}

func (o OrderGrpcServiceServer) DeliverOrder(
	ctx context.Context,
	req *grpcOrderService.DeliverOrderReq,
) (*grpcOrderService.DeliverOrderRes, error) {
	o.ordersMetrics.UpdateShoppingCartGrpcRequests.Add(ctx, 1, grpcMetricsAttr)
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	orderIdUUID, err := uuid.FromString(req.OrderId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_DeliverOrder.uuid.FromString] error in converting uuid",
		)
		o.logger.Errorf(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_DeliverOrder.uuid.FromString] err: %v",
				badRequestErr,
			),
		)
		return nil, badRequestErr
	}

	command := acceptOrderCommandV1.NewDeliverOrder(orderIdUUID)

	result, err := mediatr.Send[*acceptOrderCommandV1.DeliverOrder, *acceptOrderDtosV1.DeliverOrderResponseDto](ctx, command)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_DeliverOrder.Send] error in sending DeliverOrder",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_DeliverOrder.Send] id: {%s}, err: %v",
				orderIdUUID,
				err,
			),
			logger.Fields{"Id": orderIdUUID},
		)
		return nil, err
	}

	return &grpcOrderService.DeliverOrderRes{OrderId: result.OrderId.String()}, nil
}
