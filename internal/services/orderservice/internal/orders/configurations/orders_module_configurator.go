package configurations

import (
	"fmt"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/web/route"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/contracts/store"
	contracts2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/fxapp/contracts"
	grpcServer "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/grpc"
	echocontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/customecho/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	orderConfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations/mappings"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations/mediatr"
	ordersContracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/services"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc"
	grpcclients "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/clients"
	ordersservice "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto"

	"github.com/go-playground/validator"
	googleGrpc "google.golang.org/grpc"
)

type OrdersModuleConfigurator struct {
	contracts2.Application
}

func NewOrdersModuleConfigurator(
	app contracts2.Application,
) *OrdersModuleConfigurator {
	return &OrdersModuleConfigurator{
		Application: app,
	}
}

func (c *OrdersModuleConfigurator) ConfigureOrdersModule() {
	c.ResolveFunc(
		func(logger logger.Logger,
			server echocontracts.EchoHttpServer,
			orderRepository repositories.OrderMongoRepository,
			orderAggregateStore store.AggregateStore[*aggregate.Order],
			catalogGrpcOptions *orderConfig.CatalogGrpcOptions,
			tracer tracing.AppTracer,
		) error {
			// config Orders Mappings
			err := mappings.ConfigureOrdersMappings()
			if err != nil {
				return err
			}

			// Create product service gRPC client from configuration
			productGrpcConfig := &grpcclients.ProductServiceGrpcClientConfig{
				Host: catalogGrpcOptions.Host,
				Port: catalogGrpcOptions.Port,
			}
			productGrpcClient, err := grpcclients.NewProductServiceGrpcClient(productGrpcConfig, logger)
			if err != nil {
				return errors.WithStack(errors.New(fmt.Sprintf(
					"failed to create product service gRPC client at %s%s: %v",
					catalogGrpcOptions.Host,
					catalogGrpcOptions.Port,
					err,
				)))
			}

			// Create product service with real gRPC client
			productService := services.NewProductService(logger, productGrpcClient)

			// config Orders Mediators
			err = mediatr.ConfigOrdersMediator(logger, orderRepository, orderAggregateStore, productService, tracer)
			if err != nil {
				return err
			}

			// Use the imports to avoid unused import errors
			var _ ordersContracts.ProductService = productService

			return nil
		},
	)
}

func (c *OrdersModuleConfigurator) MapOrdersEndpoints() {
	// config Orders Http Endpoints
	c.ResolveFuncWithParamTag(func(endpoints []route.Endpoint) {
		for _, endpoint := range endpoints {
			endpoint.MapEndpoint()
		}
	}, `group:"order-routes"`,
	)

	// config Orders Grpc Endpoints
	c.ResolveFunc(
		func(ordersGrpcServer grpcServer.GrpcServer, ordersMetrics *contracts.OrdersMetrics, logger logger.Logger, validator *validator.Validate) error {
			orderGrpcService := grpc.NewOrderGrpcService(logger, validator, ordersMetrics)
			ordersGrpcServer.GrpcServiceBuilder().RegisterRoutes(func(server *googleGrpc.Server) {
				ordersservice.RegisterOrdersServiceServer(server, orderGrpcService)
			})
			return nil
		},
	)
}
