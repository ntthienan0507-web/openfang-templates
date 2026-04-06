// config.go implements config package logic for {{SERVICE}} (internal/config/config.go).
package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gitlab.com/btaskee/go-services-model-v2/database"
	"gitlab.com/btaskee/go-services-model-v2/globalConstant"
	"gitlab.com/btaskee/go-services-model-v2/globalLib/kafka"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig         `mapstructure:"server"`
	Database DatabaseConfig       `mapstructure:"database"`
	EventBus kafka.EventBusConfig `mapstructure:"eventbus"`
	GRPC     GRPCConfig           `mapstructure:"grpc"`
	Logging  LoggingConfig        `mapstructure:"logging"`
	Tracing  TracingConfig        `mapstructure:"tracing"`
}

// GRPCConfig represents gRPC client configurations.
// TODO: Replace with your service's gRPC dependencies
type GRPCConfig struct {
	// ExampleService GRPCClientConfig `mapstructure:"example_service"`
}

// GRPCClientConfig represents a single gRPC client configuration
type GRPCClientConfig struct {
	Address string `mapstructure:"address"`
	Timeout string `mapstructure:"timeout"`
}

// TracingConfig represents tracing configuration
type TracingConfig struct {
	Enabled      *bool   `mapstructure:"enabled"`
	ServiceName  string  `mapstructure:"service_name"`
	Environment  string  `mapstructure:"environment"`
	OTLPEndpoint string  `mapstructure:"otlp_endpoint"`
	OTLPInsecure bool    `mapstructure:"otlp_insecure"`
	SamplingRate float64 `mapstructure:"sampling_rate"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port           string `mapstructure:"port"`
	ServiceName    string `mapstructure:"service_name"`
	InternalAPIKey string `mapstructure:"internal_api_key"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	MongoDB database.MongoDBConfig `mapstructure:"mongodb"`
	Redis   database.RedisConfig   `mapstructure:"redis"`
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

// LoadConfig loads configuration based on APPLICATION_MODE
func LoadConfig() (*Config, error) {
	logger := zap.Must(zap.NewProduction())
	defer logger.Sync()

	appMode := globalConstant.LoadApplicationMode()
	logger.Info("Loading configuration", zap.String("environment", fmt.Sprintf("%s", appMode)))

	configPath := fmt.Sprintf("config/%s/config.yaml", appMode)
	logger.Info("Config file path resolved", zap.String("path", configPath))

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s (environment: %s)", configPath, appMode)
	}

	config := &Config{}
	v := viper.New()
	v.SetConfigFile(configPath)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config from %s: %w", configPath, err)
	}

	if appMode.IsProduction() {
		if mongoConnection := os.Getenv("MONGO_CONNECTION"); mongoConnection != "" {
			config.Database.MongoDB.URI = mongoConnection
		}
		if password := os.Getenv("REDIS_PASSWORD"); password != "" {
			config.Database.Redis.Password = password
		}
	}

	// Internal API key can be set via env in any environment
	if internalAPIKey := os.Getenv("INTERNAL_API_KEY"); internalAPIKey != "" {
		config.Server.InternalAPIKey = internalAPIKey
	}

	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("config validation failed for environment %s: %w", appMode.String(), err)
	}

	logger.Info("Configuration loaded successfully", zap.String("environment", appMode.String()))
	return config, nil
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	if config.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}
	if config.Database.MongoDB.URI == "" {
		return fmt.Errorf("MongoDB URI is required")
	}
	if config.Database.MongoDB.Database == "" {
		return fmt.Errorf("MongoDB database is required")
	}
	if config.Database.Redis.Address == "" {
		return fmt.Errorf("Redis address is required")
	}
	if len(config.EventBus.Brokers) == 0 {
		return fmt.Errorf("Kafka brokers are required")
	}
	if config.EventBus.ClientID == "" {
		return fmt.Errorf("Kafka client ID is required")
	}
	if config.EventBus.ConsumerGroup == "" {
		return fmt.Errorf("Kafka consumer group is required")
	}
	if config.Logging.Level == "" {
		return fmt.Errorf("logging level is required")
	}
	if config.Logging.Format == "" {
		return fmt.Errorf("logging format is required")
	}
	return nil
}

// ToEventBusConfig converts the config to EventBusConfig for the domain layer
func (c *Config) ToEventBusConfig() *kafka.EventBusConfig {
	return &c.EventBus
}
