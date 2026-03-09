package event

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

// Bus manages NATS connections and provides publish/subscribe operations.
type Bus struct {
	conn   *nats.Conn
	logger *slog.Logger

	mu            sync.RWMutex
	subscriptions map[string]*nats.Subscription
}

// BusConfig holds NATS connection parameters.
type BusConfig struct {
	URL            string // "nats://localhost:4222"
	Name           string // connection name
	MaxReconnects  int
	ReconnectWait  time.Duration
}

// NewBus creates a NATS event Bus.
func NewBus(cfg BusConfig, logger *slog.Logger) (*Bus, error) {
	if cfg.URL == "" {
		cfg.URL = nats.DefaultURL
	}
	if cfg.Name == "" {
		cfg.Name = "ora-kernel"
	}
	if cfg.MaxReconnects == 0 {
		cfg.MaxReconnects = 60
	}
	if cfg.ReconnectWait == 0 {
		cfg.ReconnectWait = 2 * time.Second
	}

	opts := []nats.Option{
		nats.Name(cfg.Name),
		nats.MaxReconnects(cfg.MaxReconnects),
		nats.ReconnectWait(cfg.ReconnectWait),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			logger.Warn("NATS disconnected", "error", err)
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			logger.Info("NATS reconnected")
		}),
		nats.ClosedHandler(func(_ *nats.Conn) {
			logger.Info("NATS connection closed")
		}),
	}

	conn, err := nats.Connect(cfg.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	logger.Info("connected to NATS", "url", cfg.URL)

	return &Bus{
		conn:          conn,
		logger:        logger,
		subscriptions: make(map[string]*nats.Subscription),
	}, nil
}

// Publish sends an event on the tenant-scoped subject.
func (b *Bus) Publish(ctx context.Context, tenantID, eventType string, data map[string]interface{}) error {
	event := &Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Source:    "kernel",
		TenantID:  tenantID,
		Timestamp: time.Now().UnixMilli(),
		Version:   "1.0",
		Data:      data,
		Metadata:  Metadata{CorrelationID: uuid.New().String()},
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	subject := SubjectForTenant(tenantID, eventType)

	if err := b.conn.Publish(subject, payload); err != nil {
		return fmt.Errorf("publish to %s: %w", subject, err)
	}

	b.logger.Debug("published event", "type", eventType, "tenant", tenantID, "subject", subject)
	return nil
}

// PublishRaw sends a pre-built Event.
func (b *Bus) PublishRaw(ctx context.Context, event *Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	subject := SubjectForTenant(event.TenantID, event.Type)
	return b.conn.Publish(subject, payload)
}

// Subscribe registers a handler for a specific event type across all tenants.
func (b *Bus) Subscribe(eventType string, handler Handler) error {
	subject := SubjectForAll(eventType)
	return b.subscribeInternal(subject, eventType, handler)
}

// SubscribeForTenant registers a handler for a specific event type for one tenant.
func (b *Bus) SubscribeForTenant(tenantID, eventType string, handler Handler) error {
	subject := SubjectForTenant(tenantID, eventType)
	return b.subscribeInternal(subject, tenantID+":"+eventType, handler)
}

// SubscribeAll subscribes to all events for a tenant.
func (b *Bus) SubscribeAll(tenantID string, handler Handler) error {
	subject := "ora." + tenantID + ".>"
	return b.subscribeInternal(subject, tenantID+":*", handler)
}

func (b *Bus) subscribeInternal(subject, key string, handler Handler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	sub, err := b.conn.Subscribe(subject, func(msg *nats.Msg) {
		var event Event
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			b.logger.Error("failed to unmarshal event", "subject", subject, "error", err)
			return
		}

		if err := handler(&event); err != nil {
			b.logger.Error("event handler failed",
				"type", event.Type,
				"tenant", event.TenantID,
				"error", err,
			)
		}
	})
	if err != nil {
		return fmt.Errorf("subscribe %s: %w", subject, err)
	}

	b.subscriptions[key] = sub
	b.logger.Info("subscribed to events", "subject", subject, "key", key)
	return nil
}

// Unsubscribe removes an event subscription.
func (b *Bus) Unsubscribe(key string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	sub, ok := b.subscriptions[key]
	if !ok {
		return nil
	}

	if err := sub.Unsubscribe(); err != nil {
		return err
	}

	delete(b.subscriptions, key)
	return nil
}

// Close drains and closes the NATS connection.
func (b *Bus) Close() error {
	b.logger.Info("closing NATS connection")
	return b.conn.Drain()
}

// IsConnected returns true if the NATS connection is active.
func (b *Bus) IsConnected() bool {
	return b.conn.IsConnected()
}

// Request performs a synchronous request/reply over NATS.
func (b *Bus) Request(ctx context.Context, subject string, data []byte, timeout time.Duration) ([]byte, error) {
	msg, err := b.conn.Request(subject, data, timeout)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", subject, err)
	}
	return msg.Data, nil
}
