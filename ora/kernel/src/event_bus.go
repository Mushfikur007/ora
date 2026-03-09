package src

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
)

// Event is a kernel event with binary-serializable payload.
type Event struct {
	ID        string    `msgpack:"id"`
	Subject   string    `msgpack:"subject"`
	Source    string    `msgpack:"source"`
	Payload   []byte    `msgpack:"payload"`
	Timestamp time.Time `msgpack:"ts"`
}

// EventHandler processes an incoming event.
type EventHandler func(ctx context.Context, evt Event) error

// EventBus provides publish/subscribe over NATS with MessagePack serialization.
type EventBus struct {
	conn   *nats.Conn
	logger *slog.Logger
	subs   []*nats.Subscription
}

// NewEventBus connects to NATS and returns a ready event bus.
func NewEventBus(cfg NATSConfig, logger *slog.Logger) (*EventBus, error) {
	opts := []nats.Option{
		nats.Name(cfg.Name),
		nats.MaxReconnects(cfg.MaxReconnects),
		nats.ReconnectWait(cfg.ReconnectWait),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			if err != nil {
				logger.Warn("nats disconnected", "error", err)
			}
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			logger.Info("nats reconnected")
		}),
	}

	conn, err := nats.Connect(cfg.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	logger.Info("nats connected", "url", cfg.URL)
	return &EventBus{conn: conn, logger: logger, subs: nil}, nil
}

// Publish serializes the event with MessagePack and publishes to NATS.
func (eb *EventBus) Publish(ctx context.Context, subject string, evt Event) error {
	evt.Subject = subject
	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now().UTC()
	}

	data, err := msgpack.Marshal(evt)
	if err != nil {
		return fmt.Errorf("msgpack marshal: %w", err)
	}

	if err := eb.conn.Publish(subject, data); err != nil {
		return fmt.Errorf("nats publish: %w", err)
	}

	return nil
}

// Subscribe registers a handler for events on the given subject.
func (eb *EventBus) Subscribe(subject string, handler EventHandler) error {
	sub, err := eb.conn.Subscribe(subject, func(msg *nats.Msg) {
		var evt Event
		if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
			eb.logger.Error("event unmarshal failed", "subject", subject, "error", err)
			return
		}

		if err := handler(context.Background(), evt); err != nil {
			eb.logger.Error("event handler failed", "subject", subject, "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("nats subscribe: %w", err)
	}

	eb.subs = append(eb.subs, sub)
	return nil
}

// QueueSubscribe registers a handler on a queue group for load-balanced consumption.
func (eb *EventBus) QueueSubscribe(subject, queue string, handler EventHandler) error {
	sub, err := eb.conn.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		var evt Event
		if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
			eb.logger.Error("event unmarshal failed", "subject", subject, "error", err)
			return
		}

		if err := handler(context.Background(), evt); err != nil {
			eb.logger.Error("event handler failed", "subject", subject, "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("nats queue subscribe: %w", err)
	}

	eb.subs = append(eb.subs, sub)
	return nil
}

// MarshalPayload encodes a value to MessagePack bytes for use as Event.Payload.
func MarshalPayload(v any) ([]byte, error) {
	return msgpack.Marshal(v)
}

// UnmarshalPayload decodes MessagePack bytes into the target value.
func UnmarshalPayload(data []byte, v any) error {
	return msgpack.Unmarshal(data, v)
}

// IsConnected returns true if the NATS connection is active.
func (eb *EventBus) IsConnected() bool {
	return eb.conn.IsConnected()
}

// Close drains subscriptions and closes the NATS connection.
func (eb *EventBus) Close() {
	for _, sub := range eb.subs {
		_ = sub.Drain()
	}
	eb.conn.Close()
}
