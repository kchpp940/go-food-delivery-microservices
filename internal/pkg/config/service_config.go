package config

import (
	"fmt"
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"

	"github.com/go-playground/validator"
)

type AppOptions struct {
	DeliveryType string `mapstructure:"deliveryType" env:"DeliveryType" validate:"required"`
	ServiceName  string `mapstructure:"serviceName" env:"ServiceName" validate:"required"`
}

func (cfg *AppOptions) GetMicroserviceNameUpper() string {
	return strings.ToUpper(cfg.ServiceName)
}

func (cfg *AppOptions) GetMicroserviceName() string {
	return cfg.ServiceName
}

type GrpcServiceDependency struct {
	Name string `mapstructure:"name" env:"Name" validate:"required"`
	Host string `mapstructure:"host" env:"Host" validate:"required"`
	Port string `mapstructure:"port" env:"Port" validate:"required"`
}

func (g *GrpcServiceDependency) Address() string {
	return fmt.Sprintf("%s%s", g.Host, g.Port)
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host" env:"Host" validate:"required"`
	Port     int    `mapstructure:"port" env:"Port" validate:"required,gt=0"`
	User     string `mapstructure:"user" env:"User" validate:"required"`
	Password string `mapstructure:"password" env:"Password"`
	DBName   string `mapstructure:"dbName" env:"DBName" validate:"required"`
	SSLMode  bool   `mapstructure:"sslMode" env:"SSLMode"`
}

type MessageQueueConfig struct {
	HostName string `mapstructure:"hostName" env:"HostName" validate:"required"`
	Port     int    `mapstructure:"port" env:"Port" validate:"required,gt=0"`
	HttpPort int    `mapstructure:"httpPort" env:"HttpPort" validate:"required,gt=0"`
	UserName string `mapstructure:"userName" env:"UserName" validate:"required"`
	Password string `mapstructure:"password" env:"Password"`
}

type ServiceConfig struct {
	AppOptions       AppOptions                        `mapstructure:"appOptions" validate:"required"`
	GrpcDependencies map[string]GrpcServiceDependency   `mapstructure:"grpcDependencies"`
	Database         *DatabaseConfig                    `mapstructure:"database" validate:"omitempty,dive"`
	MessageQueue     MessageQueueConfig                `mapstructure:"messageQueue" validate:"required,dive"`
}

func BindServiceConfig[T any](environment environment.Environment) (T, error) {
	cfg, err := BindConfig[T](environment)
	if err != nil {
		return *new(T), err
	}

	validate := validator.New()
	validate.RegisterStructValidation(validateGrpcDependencies, ServiceConfig{})
	if err := validate.Struct(cfg); err != nil {
		return *new(T), fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

func validateGrpcDependencies(sl validator.StructLevel) {
	sc := sl.Current().Interface().(ServiceConfig)
	
	for name, dep := range sc.GrpcDependencies {
		if dep.Name == "" {
			sl.ReportError(dep.Name, "Name", "name", "required", name)
		}
		if dep.Host == "" {
			sl.ReportError(dep.Host, "Host", "host", "required", name)
		}
		if dep.Port == "" {
			sl.ReportError(dep.Port, "Port", "port", "required", name)
		}
	}
}
