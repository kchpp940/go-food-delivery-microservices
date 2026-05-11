package config

import (
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/elasticsearch"
	grpcconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/grpc/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mongodb"
	rabbitmqconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/rabbitmq/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/redis"
	validatorUtil "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils/validator"

	"emperror.dev/errors"
)

type Config struct {
	AppOptions AppOptions `mapstructure:"appOptions" env:"AppOptions"`
}

func NewConfig(env environment.Environment) (*Config, error) {
	cfg, err := config.BindConfig[*Config](env)
	if err != nil {
		return nil, err
	}

	if err := validateAllConfigs(env); err != nil {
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

	redisCfg, err := config.BindConfigKey[*redis.RedisOptions]("redisOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load redis config")
	}
	if err := validatorUtil.Validate(redisCfg); err != nil {
		return errors.WrapIf(err, "failed to validate redis config")
	}

	grpcCfg, err := config.BindConfigKey[*grpcconfig.GrpcOptions]("grpcOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load grpc config")
	}
	if err := validatorUtil.Validate(grpcCfg); err != nil {
		return errors.WrapIf(err, "failed to validate grpc config")
	}

	elasticCfg, err := config.BindConfigKey[*elasticsearch.ElasticOptions]("elasticOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load elasticsearch config")
	}
	if err := validatorUtil.Validate(elasticCfg); err != nil {
		return errors.WrapIf(err, "failed to validate elasticsearch config")
	}

	return nil
}

type AppOptions struct {
	DeliveryType string `mapstructure:"deliveryType" env:"DeliveryType"`
	ServiceName  string `mapstructure:"serviceName"  env:"serviceName"`
}

func (cfg *AppOptions) GetMicroserviceNameUpper() string {
	return strings.ToUpper(cfg.ServiceName)
}

func (cfg *AppOptions) GetMicroserviceName() string {
	return cfg.ServiceName
}
