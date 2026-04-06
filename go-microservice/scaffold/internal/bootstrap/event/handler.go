package event

import (
	"context"

	appconfig "{{MODULE}}/internal/config"

	"go.uber.org/zap"
)

// BootstrapEventHandler sets up event consumers/handlers for the service.
// TODO: Wire your Kafka consumer using the btaskee shared kafka library:
//   kafkaLib "gitlab.com/btaskee/go-services-model-v2/globalLib/kafka"
func BootstrapEventHandler(ctx context.Context, cfg *appconfig.Config, logger *zap.Logger) error {
	return nil
}
