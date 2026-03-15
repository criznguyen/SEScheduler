package events

import (
	"strings"
)

// BrokerConfig supplies broker connection for the factory.
type BrokerConfig struct {
	BrokerType      string // "kafka" | "rabbitmq" | "" = noop
	BrokerKafkaAddr string
	BrokerRabbitURL string
}

// NewEventBus returns an EventBus implementation based on cfg.BrokerType.
// - "kafka" (case-insensitive) → KafkaBus (uses BrokerKafkaAddr)
// - "rabbitmq" (case-insensitive) → RabbitBus (uses BrokerRabbitURL)
// - otherwise → NoopBus
func NewEventBus(cfg BrokerConfig) (EventBus, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.BrokerType)) {
	case "kafka":
		return NewKafkaBus(cfg.BrokerKafkaAddr)
	case "rabbitmq":
		return NewRabbitBus(cfg.BrokerRabbitURL)
	default:
		return NoopBus{}, nil
	}
}
