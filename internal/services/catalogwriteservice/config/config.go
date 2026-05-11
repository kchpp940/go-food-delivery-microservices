package config

import (
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"

	"github.com/go-playground/validator"
)

type Config struct {
	config.ServiceConfig `mapstructure:",squash"`
}

func NewConfig(environment environment.Environment) (*Config, error) {
	cfg, err := config.BindServiceConfig[*Config](environment)
	if err != nil {
		return nil, err
	}

	validate := validator.New()
	if cfg.Database == nil {
		return nil, fmt.Errorf("configuration validation failed: Database is required for catalogwriteservice")
	}
	if err := validate.Struct(cfg.Database); err != nil {
		return nil, fmt.Errorf("configuration validation failed: Database validation failed: %w", err)
	}

	return cfg, nil
}
