//go:build unit
// +build unit

package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/constants"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func createTempConfigFile(t *testing.T, configMap map[string]interface{}) string {
	t.Helper()

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.test.json")

	configJSON, err := json.MarshalIndent(configMap, "", "  ")
	require.NoError(t, err)

	err = os.WriteFile(configPath, configJSON, 0644)
	require.NoError(t, err)

	return tempDir
}

func getValidConfig() map[string]interface{} {
	return map[string]interface{}{
		"appOptions": map[string]interface{}{
			"serviceName":  "orderservice",
			"deliveryType": "http",
		},
		"grpcOptions": map[string]interface{}{
			"name":        "orderservice",
			"port":        ":3302",
			"host":        "localhost",
			"development": true,
		},
		"echoHttpOptions": map[string]interface{}{
			"name":        "orderservice",
			"port":        ":6002",
			"development": true,
			"timeout":     30,
			"basePath":    "/api/v1",
			"host":        "http://localhost",
			"ordersPath":  "orders",
		},
		"logOptions": map[string]interface{}{
			"level":         "debug",
			"logType":       0,
			"callerEnabled": false,
		},
		"mongoDbOptions": map[string]interface{}{
			"host":     "localhost",
			"port":     27017,
			"user":     "admin",
			"password": "admin",
			"database": "orders_service",
			"useAuth":  true,
		},
		"rabbitmqOptions": map[string]interface{}{
			"autoStart":    false,
			"reconnecting": false,
			"rabbitmqHostOptions": map[string]interface{}{
				"userName": "guest",
				"password": "guest",
				"hostName": "localhost",
				"port":     5672,
				"httpPort": 15672,
			},
		},
		"eventStoreDbOptions": map[string]interface{}{
			"host":     "localhost",
			"httpPort": 2113,
			"tcpPort":  1113,
			"subscription": map[string]interface{}{
				"subscriptionId": "orders-subscription",
				"prefix":         []string{"order-"},
			},
		},
	}
}

func resetViper() {
	viper.Reset()
}

func Test_Config_Load_ValidConfig(t *testing.T) {
	resetViper()
	t.Cleanup(resetViper)

	validConfig := getValidConfig()
	tempDir := createTempConfigFile(t, validConfig)

	viper.Set(constants.ConfigPath, tempDir)
	viper.Set(constants.AppRootPath, tempDir)

	cfg, err := NewConfig(environment.Test)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	require.Equal(t, "orderservice", cfg.AppOptions.ServiceName)
}

func Test_Config_Load_MissingRabbitMQConfig(t *testing.T) {
	resetViper()
	t.Cleanup(resetViper)

	configMap := getValidConfig()
	delete(configMap, "rabbitmqOptions")

	tempDir := createTempConfigFile(t, configMap)
	viper.Set(constants.ConfigPath, tempDir)
	viper.Set(constants.AppRootPath, tempDir)

	cfg, err := NewConfig(environment.Test)
	require.Error(t, err)
	require.Nil(t, cfg)
	require.Contains(t, strings.ToLower(err.Error()), "rabbitmqhostoptions")
}

func Test_Config_Load_MissingRabbitMQHostOptions(t *testing.T) {
	resetViper()
	t.Cleanup(resetViper)

	configMap := getValidConfig()
	configMap["rabbitmqOptions"] = map[string]interface{}{
		"autoStart":    false,
		"reconnecting": false,
	}

	tempDir := createTempConfigFile(t, configMap)
	viper.Set(constants.ConfigPath, tempDir)
	viper.Set(constants.AppRootPath, tempDir)

	cfg, err := NewConfig(environment.Test)
	require.Error(t, err)
	require.Nil(t, cfg)
	require.Contains(t, strings.ToLower(err.Error()), "rabbitmqhostoptions")
}

func Test_Config_Load_MissingMongoDBConfig(t *testing.T) {
	resetViper()
	t.Cleanup(resetViper)

	configMap := getValidConfig()
	delete(configMap, "mongoDbOptions")

	tempDir := createTempConfigFile(t, configMap)
	viper.Set(constants.ConfigPath, tempDir)
	viper.Set(constants.AppRootPath, tempDir)

	cfg, err := NewConfig(environment.Test)
	require.Error(t, err)
	require.Nil(t, cfg)
	require.Contains(t, strings.ToLower(err.Error()), "host")
}

func Test_Config_Load_MissingGrpcHost(t *testing.T) {
	resetViper()
	t.Cleanup(resetViper)

	configMap := getValidConfig()
	grpcOpts := configMap["grpcOptions"].(map[string]interface{})
	delete(grpcOpts, "host")

	tempDir := createTempConfigFile(t, configMap)
	viper.Set(constants.ConfigPath, tempDir)
	viper.Set(constants.AppRootPath, tempDir)

	cfg, err := NewConfig(environment.Test)
	require.Error(t, err)
	require.Nil(t, cfg)
	require.Contains(t, strings.ToLower(err.Error()), "host")
}

func Test_Config_Load_MissingEventStoreDBConfig(t *testing.T) {
	resetViper()
	t.Cleanup(resetViper)

	configMap := getValidConfig()
	delete(configMap, "eventStoreDbOptions")

	tempDir := createTempConfigFile(t, configMap)
	viper.Set(constants.ConfigPath, tempDir)
	viper.Set(constants.AppRootPath, tempDir)

	cfg, err := NewConfig(environment.Test)
	require.Error(t, err)
	require.Nil(t, cfg)
	require.Contains(t, strings.ToLower(err.Error()), "host")
}
