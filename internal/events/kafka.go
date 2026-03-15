package events

import (
	"context"
	"fmt"
	"sync"

	"github.com/segmentio/kafka-go"
)

// KafkaBus implements EventBus using Kafka.
type KafkaBus struct {
	addr  string
	writer *kafka.Writer
	mu     sync.Mutex
}

// NewKafkaBus creates a Kafka-backed EventBus. addr is the broker address (e.g. "localhost:9092").
func NewKafkaBus(addr string) (*KafkaBus, error) {
	if addr == "" {
		return nil, fmt.Errorf("kafka addr is required")
	}
	return &KafkaBus{
		addr: addr,
		writer: &kafka.Writer{
			Addr:  kafka.TCP(addr),
			Balancer: &kafka.LeastBytes{},
		},
	}, nil
}

// Publish sends payload to the given topic. key is used as message key (partitioning).
func (b *KafkaBus) Publish(ctx context.Context, topic string, payload []byte, key string) (messageID string, err error) {
	b.mu.Lock()
	w := b.writer
	b.mu.Unlock()
	if w == nil {
		return "", fmt.Errorf("kafka writer closed")
	}
	msg := kafka.Message{
		Topic: topic,
		Value: payload,
	}
	if key != "" {
		msg.Key = []byte(key)
	}
	err = w.WriteMessages(ctx, msg)
	if err != nil {
		return "", err
	}
	// kafka-go Writer doesn't expose offset in sync write; use a placeholder or partition/offset if we had them
	return "kafka:" + topic + ":" + key, nil
}

// Subscribe starts a consumer for the topic and calls handler for each message. Blocks until ctx is cancelled.
func (b *KafkaBus) Subscribe(ctx context.Context, topic string, handler func(msg []byte) error) error {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{b.addr},
		Topic:   topic,
		GroupID: "sescheduler-consumer",
	})
	defer r.Close()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		m, err := r.ReadMessage(ctx)
		if err != nil {
			return err
		}
		if err := handler(m.Value); err != nil {
			return err
		}
	}
}

// Close releases Kafka resources.
func (b *KafkaBus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.writer != nil {
		err := b.writer.Close()
		b.writer = nil
		return err
	}
	return nil
}

// Ensure KafkaBus implements EventBus at compile time.
var _ EventBus = (*KafkaBus)(nil)
