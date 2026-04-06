// base.go — Kafka adapter base for {{SERVICE}}.
// This file is intentionally minimal because the btaskee shared library
// (gitlab.com/btaskee/go-services-model-v2/globalLib/kafka) provides:
//   - KafkaPublisher: for producing messages
//   - EventBusConfig: for configuration
//   - NewKafkaPublisher(): constructor
//
// The publisher.go file wraps the shared library with domain-specific publish methods.
package kafka
