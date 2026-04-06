// publisher.go implements kafka package logic for {{SERVICE}} (internal/adapters/outbound/kafka/publisher.go).
package kafka

import (
	"context"
	"errors"

	domainErrors "{{MODULE}}/internal/domain/errors"
	// TODO: Import your publisher port interface
	// publisherPort "{{MODULE}}/internal/ports/outbound/publisher"
	"gitlab.com/btaskee/go-services-model-v2/bTracing"
	"gitlab.com/btaskee/go-services-model-v2/globalConstant/topics"
	kafkaLib "gitlab.com/btaskee/go-services-model-v2/globalLib/kafka"
	"gitlab.com/btaskee/go-services-model-v2/globalModel/errkit"
	"gitlab.com/btaskee/go-services-model-v2/globalModel/events"
	"go.uber.org/zap"
)

// TODO: Replace with your service's event source constant
const eventSource = "{{SERVICE}}"

// KafkaEventPublisher publishes domain events to Kafka topics.
// TODO: Rename to match your domain (e.g., KafkaOrderPublisher, KafkaPaymentPublisher)
type KafkaEventPublisher struct {
	publisher *kafkaLib.Publisher
	logger    *zap.Logger
}

// NewKafkaEventPublisher creates a new Kafka event publisher.
// TODO: Update the return type to match your publisher port interface.
func NewKafkaEventPublisher(publisher *kafkaLib.Publisher, logger *zap.Logger) *KafkaEventPublisher {
	return &KafkaEventPublisher{publisher: publisher, logger: logger}
}

// publishEvent is the generic event publishing method using the btaskee shared event/tracing model.
func (p *KafkaEventPublisher) publishEvent(ctx context.Context, eventType string, topic string, key string, payload interface{}) error {
	if p.publisher == nil {
		p.logger.Warn("Kafka publisher not initialized, skipping publish",
			zap.String("topic", topic))
		return nil
	}

	eventContext, _ := bTracing.GetEventContext(ctx)
	eventContext = eventContext.Next().
		WithEventType(eventType).
		WithSource(eventSource).
		WithVersion(string(events.EventVersionV1)).
		WithEventStatus(string(events.StatusSuccess))
	ctx = bTracing.AddEventContext(ctx, eventContext)

	event := &events.Event{
		BaseResponseEvent: eventContext.BuildResponseEvent(),
		Payload:           payload,
	}

	if err := p.publisher.Publish(ctx, topic, key, event); err != nil {
		p.logger.Error("Failed to publish event",
			zap.String("topic", topic),
			zap.String("eventType", eventType),
			zap.Error(err),
		)
		return domainErrors.ErrInternalServer.WithError(err)
	}

	p.logger.Info("Event published",
		zap.String("topic", topic),
		zap.String("eventType", eventType),
	)
	return nil
}

// publishFailedEvent publishes a failure event with error details.
func (p *KafkaEventPublisher) publishFailedEvent(ctx context.Context, key string, eventType string, topic string, err error) error {
	if p.publisher == nil {
		p.logger.Warn("Kafka publisher not initialized, skipping publish",
			zap.String("topic", topic))
		return nil
	}

	var ae *errkit.AppErr
	errors.As(err, &ae)

	eventContext, _ := bTracing.GetEventContext(ctx)
	eventContext = eventContext.Next().
		WithEventType(eventType).
		WithSource(eventSource).
		WithVersion(string(events.EventVersionV1)).
		WithEventStatus(string(events.StatusError))
	ctx = bTracing.AddEventContext(ctx, eventContext)

	var payload interface{} = ae
	if ae == nil {
		payload = map[string]string{"error": err.Error()}
	}

	event := &events.Event{
		BaseResponseEvent: eventContext.BuildResponseEvent(),
		Payload:           payload,
	}

	if err := p.publisher.Publish(ctx, topic, key, event); err != nil {
		p.logger.Error("Failed to publish event",
			zap.String("topic", topic),
			zap.String("eventType", eventType),
			zap.Error(err),
		)
		return domainErrors.ErrInternalServer.WithError(err)
	}

	p.logger.Info("Event published",
		zap.String("topic", topic),
		zap.String("eventType", eventType),
	)
	return nil
}

// TODO: Add your domain-specific publish methods. Examples:
//
// func (p *KafkaEventPublisher) PublishItemCreated(ctx context.Context, itemId string) error {
//     payload := map[string]interface{}{
//         "itemId": itemId,
//     }
//     return p.publishEvent(ctx, "ITEM_CREATED", topics.TopicYourServiceEvent, itemId, payload)
// }
//
// func (p *KafkaEventPublisher) PublishItemFailed(ctx context.Context, itemId string, err error) error {
//     return p.publishFailedEvent(ctx, itemId, "ITEM_FAILED", topics.TopicYourServiceEvent, err)
// }

// TODO: Use topic constants from the shared library, e.g.:
//
//	topics.TopicCommunityInteractionEvent
//	topics.TopicYourDomainEvent
//
// Remove the blank import suppressor below once you have real publish methods.
var _ = topics.TopicCommunityInteractionEvent
