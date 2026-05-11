package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
	"github.com/stretchr/testify/require"
)

func TestConfigValidation_MissingMessageQueue(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "config-test")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	configContent := map[string]interface{}{
		"appOptions": map[string]interface{}{
			"serviceName":  "orderservice",
			"deliveryType": "http",
		},
		"grpcDependencies": map[string]interface{}{
			"catalogwriteservice": map[string]interface{}{
				"name": "catalogwriteservice",
				"host": "localhost",
				"port": ":6003",
			},
		},
	}

	configFile := filepath.Join(tempDir, "config.development.json")
	data, err := json.MarshalIndent(configContent, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(configFile, data, 0644)
	require.NoError(t, err)

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer os.Chdir(originalWD)
	err = os.Chdir(tempDir)
	require.NoError(t, err)

	env := environment.ConfigAppEnv(environment.Development)
	_, err = NewConfig(env)

	require.Error(t, err, "Expected error when messageQueue is missing")
	require.Contains(t, err.Error(), "configuration validation failed")
}

func TestConfigValidation_MissingCatalogWriteServiceDependency(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "config-test")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	configContent := map[string]interface{}{
		"appOptions": map[string]interface{}{
			"serviceName":  "orderservice",
			"deliveryType": "http",
		},
		"messageQueue": map[string]interface{}{
			"hostName": "localhost",
			"port":     5672,
			"httpPort": 15672,
			"userName": "guest",
			"password": "guest",
		},
		"grpcDependencies": map[string]interface{}{
			"catalogreadservice": map[string]interface{}{
				"name": "catalogreadservice",
				"host": "localhost",
				"port": ":6004",
			},
		},
	}

	configFile := filepath.Join(tempDir, "config.development.json")
	data, err := json.MarshalIndent(configContent, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(configFile, data, 0644)
	require.NoError(t, err)

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer os.Chdir(originalWD)
	err = os.Chdir(tempDir)
	require.NoError(t, err)

	env := environment.ConfigAppEnv(environment.Development)
	cfg, err := NewConfig(env)
	require.NoError(t, err, "Config should load successfully")

	_, err = NewGrpcClients(GrpcClientParams{
		Config: cfg,
	})

	require.Error(t, err, "Expected error when catalogwriteservice grpc dependency is missing")
	require.Contains(t, err.Error(), "catalogwriteservice grpc dependency not found in config")
}

func TestConfigValidation_InvalidGrpcDependency(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "config-test")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	configContent := map[string]interface{}{
		"appOptions": map[string]interface{}{
			"serviceName":  "orderservice",
			"deliveryType": "http",
		},
		"messageQueue": map[string]interface{}{
			"hostName": "localhost",
			"port":     5672,
			"httpPort": 15672,
			"userName": "guest",
			"password": "guest",
		},
		"grpcDependencies": map[string]interface{}{
			"catalogwriteservice": map[string]interface{}{
				"name": "catalogwriteservice",
				"host": "",
				"port": ":6003",
			},
		},
	}

	configFile := filepath.Join(tempDir, "config.development.json")
	data, err := json.MarshalIndent(configContent, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(configFile, data, 0644)
	require.NoError(t, err)

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer os.Chdir(originalWD)
	err = os.Chdir(tempDir)
	require.NoError(t, err)

	env := environment.ConfigAppEnv(environment.Development)
	_, err = NewConfig(env)

	require.Error(t, err, "Expected error when grpc dependency host is empty")
	require.Contains(t, err.Error(), "configuration validation failed")
}

func TestConfigValidation_ValidConfig(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "config-test")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	configContent := map[string]interface{}{
		"appOptions": map[string]interface{}{
			"serviceName":  "orderservice",
			"deliveryType": "http",
		},
		"messageQueue": map[string]interface{}{
			"hostName": "localhost",
			"port":     5672,
			"httpPort": 15672,
			"userName": "guest",
			"password": "guest",
		},
		"grpcDependencies": map[string]interface{}{
			"catalogwriteservice": map[string]interface{}{
				"name": "catalogwriteservice",
				"host": "localhost",
				"port": ":6003",
			},
			"catalogreadservice": map[string]interface{}{
				"name": "catalogreadservice",
				"host": "localhost",
				"port": ":6004",
			},
		},
	}

	configFile := filepath.Join(tempDir, "config.development.json")
	data, err := json.MarshalIndent(configContent, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(configFile, data, 0644)
	require.NoError(t, err)

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer os.Chdir(originalWD)
	err = os.Chdir(tempDir)
	require.NoError(t, err)

	env := environment.ConfigAppEnv(environment.Development)
	cfg, err := NewConfig(env)

	require.NoError(t, err, "Expected no error for valid config")
	require.NotNil(t, cfg)
	require.NotEmpty(t, cfg.GrpcDependencies)
	require.Contains(t, cfg.GrpcDependencies, "catalogwriteservice")
}
