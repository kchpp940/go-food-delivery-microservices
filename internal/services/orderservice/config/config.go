package config

import (
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
	esdbconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/eventstroredb/config"
	grpcconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/grpc/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mongodb"
	rabbitmqconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/rabbitmq/config"
	validatorUtil "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils/validator"

	"emperror.dev/errors"
)

type Config struct {
	AppOptions AppOptions `mapstructure:"appOptions"`
}

func NewConfig(environment environment.Environment) (*Config, error) {
	cfg, err := config.BindConfig[*Config](environment)
	if err != nil {
		return nil, err
	}

	if err := validateAllConfigs(environment); err != nil {
		return nil, err
	}

	return cfg, nil
}

func validateAllConfigs(environment environment.Environment) error {
	rabbitmqCfg, err := rabbitmqconfig.ProvideConfig(environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load rabbitmq config")
	}
	if err := validatorUtil.Validate(rabbitmqCfg); err != nil {
		return errors.WrapIf(err, "failed to validate rabbitmq config")
	}

	mongoCfg, err := config.BindConfigKey[*mongodb.MongoDbOptions]("mongoDbOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load mongodb config")
	}
	if err := validatorUtil.Validate(mongoCfg); err != nil {
		return errors.WrapIf(err, "failed to validate mongodb config")
	}

	grpcCfg, err := config.BindConfigKey[*grpcconfig.GrpcOptions]("grpcOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load grpc config")
	}
	if err := validatorUtil.Validate(grpcCfg); err != nil {
		return errors.WrapIf(err, "failed to validate grpc config")
	}

	esdbCfg, err := config.BindConfigKey[*esdbconfig.EventStoreDbOptions]("eventStoreDbOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load eventstoredb config")
	}
	if err := validatorUtil.Validate(esdbCfg); err != nil {
		return errors.WrapIf(err, "failed to validate eventstoredb config")
	}

	return nil
}

type AppOptions struct {
	DeliveryType string `mapstructure:"deliveryType"`
	ServiceName  string `mapstructure:"serviceName"`
}

func (cfg *AppOptions) GetMicroserviceNameUpper() string {
	return strings.ToUpper(cfg.ServiceName)
}

func (cfg *AppOptions) GetMicroserviceName() string {
	return cfg.ServiceName
}
