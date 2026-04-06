// main.go implements main package logic for {{SERVICE}} (cmd/server/main.go).
package main

// @title {{SERVICE}} API
// @version 1.0
// @description TODO: Replace with your service description
// @host localhost:8080
// @BasePath /api/v1/{{SERVICE}}

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	httpAdapter "{{MODULE}}/internal/adapters/inbound/http"
	// TODO: Uncomment outbound adapters as needed
	// grpcAdapter "{{MODULE}}/internal/adapters/outbound/grpc"
	kafkaAdapter "{{MODULE}}/internal/adapters/outbound/kafka"
	"{{MODULE}}/internal/adapters/outbound/mongodb"
	redisAdapter "{{MODULE}}/internal/adapters/outbound/redis"
	// TODO: Import your use cases
	// "{{MODULE}}/internal/application/usecases/exampleUsecase"
	"{{MODULE}}/internal/config"
	"{{MODULE}}/local"

	"gitlab.com/btaskee/go-services-model-v2/database"
	kafkaLib "gitlab.com/btaskee/go-services-model-v2/globalLib/kafka"
	"gitlab.com/btaskee/go-services-model-v2/globalLib/redisCache"
	"gitlab.com/btaskee/go-services-model-v2/globalConstant"
	appLogger "gitlab.com/btaskee/go-services-model-v2/logger"
	"gitlab.com/btaskee/go-services-model-v2/tracing"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger, err := initLogger()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()
	defer func() {
		if r := recover(); r != nil {
			logger.Error("Application panic recovered",
				zap.Any("panic", r),
				zap.String("stackTrace", string(debug.Stack())),
			)
		}
	}()

	logger.Info("Starting service",
		zap.String("version", "1.0.0"),
		zap.String("port", cfg.Server.Port),
	)

	// Initialize tracing
	tracerCleanup, err := initTracing(cfg, logger)
	if err != nil {
		logger.Warn("Failed to initialize tracing, continuing without tracing",
			zap.Error(err),
		)
	}
	if tracerCleanup != nil {
		defer tracerCleanup()
	}

	// Create context for application lifecycle
	ctx := context.Background()

	// ========================================
	// Initialize Event Bus (Kafka)
	// ========================================
	var kafkaPublisher *kafkaLib.KafkaPublisher
	if len(cfg.EventBus.Brokers) > 0 && cfg.EventBus.Brokers[0] != "infrastructure-address:9092" {
		kafkaPublisherConfig := cfg.ToEventBusConfig()
		var err error
		kafkaPublisher, err = kafkaLib.NewKafkaPublisher(kafkaPublisherConfig, logger)
		if err != nil {
			logger.Warn("Failed to initialize Kafka publisher, continuing without it", zap.Error(err))
		}
	} else {
		logger.Info("Kafka publisher skipped (no real broker configured)")
	}

	// ========================================
	// Initialize Infrastructure Layer
	// ========================================

	// Create MongoDB client
	dbClient, err := database.NewMongoDBClient(&cfg.Database.MongoDB, logger)
	if err != nil {
		logger.Fatal("Failed to create MongoDB client", zap.Error(err))
	}

	// Connect to MongoDB
	if err := dbClient.Connect(ctx); err != nil {
		logger.Fatal("Failed to connect to MongoDB", zap.Error(err))
	}
	defer dbClient.Disconnect(ctx)

	logger.Info("MongoDB connected",
		zap.String("database", cfg.Database.MongoDB.Database),
	)

	// Initialize Redis
	redisConfigMap := map[string]interface{}{
		"address":  cfg.Database.Redis.Address,
		"password": cfg.Database.Redis.Password,
	}
	redisClient := redisCache.NewRedisCache(redisConfigMap)
	logger.Info("Redis initialized", zap.String("address", cfg.Database.Redis.Address))

	// Initialize cache adapter
	cacheService := redisAdapter.NewRedisCacheAdapter(redisClient, "{{SERVICE}}", logger)
	_ = cacheService // TODO: Wire into use cases

	// ========================================
	// Initialize Repositories (Outbound Ports)
	// ========================================
	isoCode := local.GetISOCode()
	_ = isoCode // TODO: Pass to your repository constructors

	// TODO: Replace with your repository initialization
	// exampleRepo := mongodb.NewMongoDBExampleRepository(dbClient, isoCode, logger)

	// ========================================
	// Initialize gRPC Clients (Optional)
	// ========================================
	// TODO: Uncomment and configure gRPC clients as needed
	// exampleServiceClient := grpcAdapter.NewExampleServiceClient(cfg.GRPC.ExampleService.Address, logger)

	// ========================================
	// Initialize Kafka Publisher
	// ========================================
	eventPublisher := kafkaAdapter.NewKafkaEventPublisher(kafkaPublisher, logger)
	_ = eventPublisher // TODO: Wire into HTTP handlers

	// ========================================
	// Initialize Application Layer (Use Cases)
	// ========================================
	// TODO: Replace with your use case initialization
	// exampleUC := exampleUsecase.NewExampleUsecase(exampleRepo, logger)

	// ========================================
	// Initialize HTTP Handlers
	// ========================================
	// TODO: Replace with your handler initialization
	// exampleHTTPHandler := httpAdapter.NewExampleHandler(exampleUC, eventPublisher, logger)

	// ========================================
	// Setup HTTP Routes
	// ========================================
	router := httpAdapter.SetupRouter(
		// TODO: Pass your handlers here
		logger,
		cfg.Server.InternalAPIKey,
	)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting HTTP server", zap.String("address", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// ========================================
	// Graceful Shutdown
	// ========================================

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server gracefully
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("Failed to shutdown HTTP server", zap.Error(err))
	}

	logger.Info("Server stopped")
}

// initLogger initializes the logger using the shared btaskee logger library.
func initLogger() (*zap.Logger, error) {
	if err := appLogger.Init(globalConstant.LoadApplicationMode().String()); err != nil {
		return nil, err
	}
	return appLogger.Base(), nil
}

// initTracing initializes the tracing provider using the shared btaskee tracing library.
func initTracing(cfg *config.Config, logger *zap.Logger) (func(), error) {
	enabled := true
	if cfg.Tracing.Enabled != nil {
		enabled = *cfg.Tracing.Enabled
	}

	serviceName := cfg.Tracing.ServiceName
	if serviceName == "" {
		serviceName = "{{SERVICE}}"
	}

	environment := cfg.Tracing.Environment
	if environment == "" {
		environment = "development"
	}

	otlpEndpoint := cfg.Tracing.OTLPEndpoint
	if otlpEndpoint == "" {
		otlpEndpoint = "localhost:4317"
	}

	samplingRate := cfg.Tracing.SamplingRate
	if samplingRate == 0 {
		samplingRate = 1.0
	}

	tracingCfg := tracing.TracingConfig{
		ServiceName:  serviceName,
		Environment:  environment,
		OTLPEndpoint: otlpEndpoint,
		OTLPInsecure: cfg.Tracing.OTLPInsecure,
		SamplingRate: samplingRate,
		Enabled:      enabled,
	}

	if enabled {
		logger.Info("Tracing enabled",
			zap.String("service_name", serviceName),
			zap.String("otlp_endpoint", otlpEndpoint),
			zap.Float64("sampling_rate", samplingRate),
		)
	} else {
		logger.Info("Tracing disabled")
	}

	provider, err := tracing.NewTracerProvider(tracingCfg)
	if err != nil {
		return nil, err
	}

	cleanup := func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := provider.Shutdown(shutdownCtx); err != nil {
			logger.Error("Failed to shutdown tracer", zap.Error(err))
		}
	}

	return cleanup, nil
}
