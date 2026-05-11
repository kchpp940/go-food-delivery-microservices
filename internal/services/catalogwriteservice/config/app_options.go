package config

import (
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
	grpcconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/grpc/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/migration"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/postgresgorm"
	rabbitmqconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/rabbitmq/config"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"
	validatorUtil "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils/validator"

	"emperror.dev/errors"
	"github.com/iancoleman/strcase"
)

type AppOptions struct {
	DeliveryType string `mapstructure:"deliveryType" env:"DeliveryType"`
	ServiceName  string `mapstructure:"serviceName"  env:"serviceName"`
}

func NewAppOptions(environment environment.Environment) (*AppOptions, error) {
	optionName := strcase.ToLowerCamel(typeMapper.GetGenericTypeNameByT[AppOptions]())
	cfg, err := config.BindConfigKey[*AppOptions](optionName, environment)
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

	gormCfg, err := config.BindConfigKey[*postgresgorm.GormOptions]("gormOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load gorm config")
	}
	if err := validatorUtil.Validate(gormCfg); err != nil {
		return errors.WrapIf(err, "failed to validate gorm config")
	}

	grpcCfg, err := config.BindConfigKey[*grpcconfig.GrpcOptions]("grpcOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load grpc config")
	}
	if err := validatorUtil.Validate(grpcCfg); err != nil {
		return errors.WrapIf(err, "failed to validate grpc config")
	}

	migrationCfg, err := config.BindConfigKey[*migration.MigrationOptions]("migrationOptions", environment)
	if err != nil {
		return errors.WrapIf(err, "failed to load migration config")
	}
	if err := validatorUtil.Validate(migrationCfg); err != nil {
		return errors.WrapIf(err, "failed to validate migration config")
	}

	return nil
}

func (cfg *AppOptions) GetMicroserviceNameUpper() string {
	return strings.ToUpper(cfg.ServiceName)
}

func (cfg *AppOptions) GetMicroserviceName() string {
	return cfg.ServiceName
}
