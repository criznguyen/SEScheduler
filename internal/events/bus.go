package events

import (
	"context"
)

// EventBus is the abstraction for Publish/Subscribe (Kafka or RabbitMQ).
type EventBus interface {
	Publish(ctx context.Context, topic string, payload []byte, key string) (messageID string, err error)
	// Subscribe starts consuming; handler is called per message. Cancel ctx to stop.
	Subscribe(ctx context.Context, topic string, handler func(msg []byte) error) error
}

// NoopBus is a no-op implementation when BROKER_TYPE is not set.
type NoopBus struct{}

func (NoopBus) Publish(ctx context.Context, topic string, payload []byte, key string) (string, error) {
	return "", nil
}

func (NoopBus) Subscribe(ctx context.Context, topic string, handler func(msg []byte) error) error {
	<-ctx.Done()
	return ctx.Err()
}
