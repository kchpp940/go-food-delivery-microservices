package infrastructure

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/elasticsearch"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/eventstroredb"
	pkgGrpc "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/grpc"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/health"
	customEcho "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/customecho"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/metrics"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/rabbitmq/configurations"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/config"
	rabbitmq2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/params"
	orderGrpc "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"

	"github.com/go-playground/validator"
	"go.uber.org/fx"
)

// https://pmihaylov.com/shared-components-go-microservices/

func provideProductServiceClient(
	cfg *config.Config,
	logger logger.Logger,
) (contracts.ProductServiceClient, error) {
	grpcClient, err := pkgGrpc.NewGrpcClient(&cfg.ProductsGrpcOptions)
	if err != nil {
		return nil, err
	}
	
	return orderGrpc.NewGrpcProductServiceClient(
		grpcClient.GetGrpcConnection(),
		logger,
	), nil
}

var Module = fx.Module(
	"infrastructurefx",
	// Modules
	core.Module,
	customEcho.Module,
	pkgGrpc.Module,
	mongodb.Module,
	elasticsearch.Module,
	eventstroredb.ModuleFunc(
		func(params params.OrderProjectionParams) eventstroredb.ProjectionBuilderFuc {
			return func(builder eventstroredb.ProjectionsBuilder) {
				builder.AddProjections(params.Projections)
			}
		},
	),
	rabbitmq.ModuleFunc(
		func() configurations.RabbitMQConfigurationBuilderFuc {
			return func(builder configurations.RabbitMQConfigurationBuilder) {
				rabbitmq2.ConfigOrdersRabbitMQ(builder)
			}
		},
	),
	health.Module,
	tracing.Module,
	metrics.Module,

	// Other provides
	fx.Provide(validator.New),
	fx.Provide(provideProductServiceClient),
)
