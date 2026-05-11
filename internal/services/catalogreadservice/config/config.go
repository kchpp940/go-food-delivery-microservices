package config

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
)

type Config struct {
	config.ServiceConfig `mapstructure:",squash"`
}

func NewConfig(environment environment.Environment) (*Config, error) {
	cfg, err := config.BindServiceConfig[*Config](environment)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
