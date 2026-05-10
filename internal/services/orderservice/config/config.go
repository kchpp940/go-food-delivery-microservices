package config

import (
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"

	"github.com/iancoleman/strcase"
)

type Config struct {
	AppOptions AppOptions `mapstructure:"appOptions"`
}

func NewConfig(environment environment.Environment) (*Config, error) {
	cfg, err := config.BindConfig[*Config](environment)
	if err != nil {
		return nil, err
	}

	return cfg, nil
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

var catalogGrpcOptionName = strcase.ToLowerCamel(typeMapper.GetGenericTypeNameByT[CatalogGrpcOptions]())

type CatalogGrpcOptions struct {
	Port        string `mapstructure:"port"        env:"CatalogTcpPort"`
	Host        string `mapstructure:"host"        env:"CatalogHost"`
	Development bool   `mapstructure:"development" env:"CatalogDevelopment"`
	Name        string `mapstructure:"name"        env:"CatalogShortTypeName"`
}

func ProvideCatalogGrpcConfig(environment environment.Environment) (*CatalogGrpcOptions, error) {
	return config.BindConfigKey[*CatalogGrpcOptions](catalogGrpcOptionName, environment)
}
