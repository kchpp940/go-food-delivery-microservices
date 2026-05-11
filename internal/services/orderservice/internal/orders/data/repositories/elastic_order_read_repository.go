package repositories

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/params"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/read_models"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/pkg/errors"
	uuid "github.com/satori/go.uuid"
)

type elasticOrderReadRepository struct {
	log           logger.Logger
	elasticClient *elasticsearch.Client
	tracer        tracing.AppTracer
}

func NewElasticOrderReadRepository(
	log logger.Logger,
	elasticClient *elasticsearch.Client,
	tracer tracing.AppTracer,
) repositories.OrderElasticRepository {
	return &elasticOrderReadRepository{log: log, elasticClient: elasticClient, tracer: tracer}
}

func (e elasticOrderReadRepository) GetAllOrders(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	return nil, errors.New("method GetAllOrders not implemented")
}

func (e elasticOrderReadRepository) GetUserOrders(
	ctx context.Context,
	params *params.UserOrdersQueryParams,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	return nil, errors.New("method GetUserOrders not implemented")
}

func (e elasticOrderReadRepository) SearchOrders(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	return nil, errors.New("method SearchOrders not implemented")
}

func (e elasticOrderReadRepository) GetOrderById(
	ctx context.Context,
	uuid uuid.UUID,
) (*read_models.OrderReadModel, error) {
	return nil, errors.New("method GetOrderById not implemented")
}

func (e elasticOrderReadRepository) GetOrderByOrderId(
	ctx context.Context,
	uuid uuid.UUID,
) (*read_models.OrderReadModel, error) {
	return nil, errors.New("method GetOrderByOrderId not implemented")
}

func (e elasticOrderReadRepository) CreateOrder(
	ctx context.Context,
	order *read_models.OrderReadModel,
) (*read_models.OrderReadModel, error) {
	return nil, errors.New("method CreateOrder not implemented")
}

func (e elasticOrderReadRepository) UpdateOrder(
	ctx context.Context,
	order *read_models.OrderReadModel,
) (*read_models.OrderReadModel, error) {
	return nil, errors.New("method UpdateOrder not implemented")
}

func (e elasticOrderReadRepository) DeleteOrderByID(ctx context.Context, uuid uuid.UUID) error {
	return errors.New("method DeleteOrderByID not implemented")
}
