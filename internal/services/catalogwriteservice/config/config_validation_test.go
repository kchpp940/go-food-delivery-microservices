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
			"serviceName":  "catalogwriteservice",
			"deliveryType": "http",
		},
		"database": map[string]interface{}{
			"host":     "localhost",
			"port":     5432,
			"user":     "postgres",
			"password": "postgres",
			"dbName":   "catalogs_write_service",
			"sslMode":  false,
		},
		"grpcDependencies": map[string]interface{}{
			"orderservice": map[string]interface{}{
				"name": "orderservice",
				"host": "localhost",
				"port": ":6005",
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
	_, err = NewConfig(env)

	require.Error(t, err, "Expected error when messageQueue is missing")
	require.Contains(t, err.Error(), "configuration validation failed")
}

func TestConfigValidation_MissingDatabase(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "config-test")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	configContent := map[string]interface{}{
		"appOptions": map[string]interface{}{
			"serviceName":  "catalogwriteservice",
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
			"orderservice": map[string]interface{}{
				"name": "orderservice",
				"host": "localhost",
				"port": ":6005",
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
	_, err = NewConfig(env)

	require.Error(t, err, "Expected error when database is missing for catalogwriteservice")
	require.Contains(t, err.Error(), "configuration validation failed")
}

func TestConfigValidation_InvalidGrpcDependencyHost(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "config-test")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	configContent := map[string]interface{}{
		"appOptions": map[string]interface{}{
			"serviceName":  "catalogwriteservice",
			"deliveryType": "http",
		},
		"messageQueue": map[string]interface{}{
			"hostName": "localhost",
			"port":     5672,
			"httpPort": 15672,
			"userName": "guest",
			"password": "guest",
		},
		"database": map[string]interface{}{
			"host":     "localhost",
			"port":     5432,
			"user":     "postgres",
			"password": "postgres",
			"dbName":   "catalogs_write_service",
			"sslMode":  false,
		},
		"grpcDependencies": map[string]interface{}{
			"orderservice": map[string]interface{}{
				"name": "orderservice",
				"host": "",
				"port": ":6005",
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
			"serviceName":  "catalogwriteservice",
			"deliveryType": "http",
		},
		"messageQueue": map[string]interface{}{
			"hostName": "localhost",
			"port":     5672,
			"httpPort": 15672,
			"userName": "guest",
			"password": "guest",
		},
		"database": map[string]interface{}{
			"host":     "localhost",
			"port":     5432,
			"user":     "postgres",
			"password": "postgres",
			"dbName":   "catalogs_write_service",
			"sslMode":  false,
		},
		"grpcDependencies": map[string]interface{}{
			"orderservice": map[string]interface{}{
				"name": "orderservice",
				"host": "localhost",
				"port": ":6005",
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
	require.NotNil(t, cfg.Database)
}
