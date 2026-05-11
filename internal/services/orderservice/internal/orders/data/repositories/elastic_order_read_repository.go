package repositories

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/params"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/read_models"

	"github.com/elastic/go-elasticsearch/v8"
	"emperror.dev/errors"
	uuid "github.com/satori/go.uuid"
)

var ErrElasticRepositoryNotImplemented = errors.New("elastic order read repository not implemented")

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
	return nil, fmt.Errorf("GetAllOrders: %w", ErrElasticRepositoryNotImplemented)
}

func (e elasticOrderReadRepository) GetUserOrders(
	ctx context.Context,
	queryParams *params.UserOrdersQueryParams,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	return nil, fmt.Errorf("GetUserOrders: %w", ErrElasticRepositoryNotImplemented)
}

func (e elasticOrderReadRepository) SearchOrders(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	return nil, fmt.Errorf("SearchOrders: %w", ErrElasticRepositoryNotImplemented)
}

func (e elasticOrderReadRepository) GetOrderById(
	ctx context.Context,
	uuid uuid.UUID,
) (*read_models.OrderReadModel, error) {
	return nil, fmt.Errorf("GetOrderById: %w", ErrElasticRepositoryNotImplemented)
}

func (e elasticOrderReadRepository) GetOrderByOrderId(
	ctx context.Context,
	uuid uuid.UUID,
) (*read_models.OrderReadModel, error) {
	return nil, fmt.Errorf("GetOrderByOrderId: %w", ErrElasticRepositoryNotImplemented)
}

func (e elasticOrderReadRepository) CreateOrder(
	ctx context.Context,
	order *read_models.OrderReadModel,
) (*read_models.OrderReadModel, error) {
	return nil, fmt.Errorf("CreateOrder: %w", ErrElasticRepositoryNotImplemented)
}

func (e elasticOrderReadRepository) UpdateOrder(
	ctx context.Context,
	order *read_models.OrderReadModel,
) (*read_models.OrderReadModel, error) {
	return nil, fmt.Errorf("UpdateOrder: %w", ErrElasticRepositoryNotImplemented)
}

func (e elasticOrderReadRepository) DeleteOrderByID(ctx context.Context, uuid uuid.UUID) error {
	return fmt.Errorf("DeleteOrderByID: %w", ErrElasticRepositoryNotImplemented)
}
