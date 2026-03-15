package events

import (
	"context"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitBus implements EventBus using RabbitMQ.
type RabbitBus struct {
	url     string
	conn    *amqp.Connection
	channel *amqp.Channel
	mu      sync.Mutex
}

// NewRabbitBus creates a RabbitMQ-backed EventBus. url is the AMQP URL (e.g. "amqp://guest:guest@localhost:5672/").
func NewRabbitBus(url string) (*RabbitBus, error) {
	if url == "" {
		return nil, fmt.Errorf("rabbitmq url is required")
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("amqp dial: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("amqp channel: %w", err)
	}
	return &RabbitBus{url: url, conn: conn, channel: ch}, nil
}

// Publish sends payload to the given topic. We use default exchange "" and routing key = topic (queue name = topic).
func (b *RabbitBus) Publish(ctx context.Context, topic string, payload []byte, key string) (messageID string, err error) {
	b.mu.Lock()
	ch := b.channel
	b.mu.Unlock()
	if ch == nil {
		return "", fmt.Errorf("rabbitmq channel closed")
	}
	// Ensure queue exists (idempotent)
	_, err = ch.QueueDeclare(topic, true, false, false, false, nil)
	if err != nil {
		return "", fmt.Errorf("queue declare: %w", err)
	}
	err = ch.PublishWithContext(ctx, "", topic, false, false, amqp.Publishing{
		ContentType: "application/octet-stream",
		Body:       payload,
	})
	if err != nil {
		return "", err
	}
	return "rabbitmq:" + topic, nil
}

// Subscribe starts a consumer for the topic and calls handler for each message. Blocks until ctx is cancelled.
func (b *RabbitBus) Subscribe(ctx context.Context, topic string, handler func(msg []byte) error) error {
	b.mu.Lock()
	ch := b.channel
	b.mu.Unlock()
	if ch == nil {
		return fmt.Errorf("rabbitmq channel closed")
	}
	_, err := ch.QueueDeclare(topic, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("queue declare: %w", err)
	}
	deliveries, err := ch.Consume(topic, "sescheduler-consumer", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("consume channel closed")
			}
			if err := handler(d.Body); err != nil {
				_ = d.Nack(false, true)
				return err
			}
			_ = d.Ack(false)
		}
	}
}

// Close releases RabbitMQ resources.
func (b *RabbitBus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	var err error
	if b.channel != nil {
		err = b.channel.Close()
		b.channel = nil
	}
	if b.conn != nil {
		if e := b.conn.Close(); e != nil && err == nil {
			err = e
		}
		b.conn = nil
	}
	return err
}

// Ensure RabbitBus implements EventBus at compile time.
var _ EventBus = (*RabbitBus)(nil)
