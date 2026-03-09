package sdk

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

// EventHandler processes an incoming event.
type EventHandler func(ctx context.Context, evt Event) error

// EventBus provides publish/subscribe access to the NATS event bus.
// Events are automatically scoped by tenant.
type EventBus struct {
	conn   *nats.Conn
	module string
	logger *slog.Logger

	mu   sync.RWMutex
	subs map[string]*nats.Subscription
}

// newEventBus creates an EventBus connected to NATS.
func newEventBus(natsURL, module string, logger *slog.Logger) (*EventBus, error) {
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}
	conn, err := nats.Connect(natsURL,
		nats.Name("ora-mod-"+module),
		nats.MaxReconnects(60),
		nats.ReconnectWait(2*time.Second),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			logger.Warn("nats disconnected", "error", err)
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			logger.Info("nats reconnected")
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	return &EventBus{
		conn:   conn,
		module: module,
		logger: logger,
		subs:   make(map[string]*nats.Subscription),
	}, nil
}

// Publish sends an event on the bus. The event is automatically
// enriched with module name, timestamp, and a unique ID.
//
// Subject format: ora.{tenant_id}.{event_type}
//
// Example:
//
//	ctx.Events().Publish(r.Context(), "inventory.stock.updated", map[string]interface{}{
//	    "product_id": "123",
//	    "quantity":   42,
//	})
func (eb *EventBus) Publish(ctx context.Context, eventType string, data map[string]interface{}) error {
	tenantID := TenantFromContext(ctx)
	if tenantID == "" {
		tenantID = "system"
	}

	evt := Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Source:    eb.module,
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Data:      data,
		Metadata: map[string]string{
			"request_id": RequestIDFromContext(ctx),
			"user_id":    UserIDFromContext(ctx),
		},
	}

	payload, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	subject := fmt.Sprintf("ora.%s.%s", tenantID, eventType)
	if err := eb.conn.Publish(subject, payload); err != nil {
		return fmt.Errorf("publish %s: %w", subject, err)
	}

	eb.logger.Debug("event published", "type", eventType, "tenant", tenantID)
	return nil
}

// Subscribe registers a handler for events of the given type across all tenants.
//
// Example:
//
//	ctx.Events().Subscribe("order.created", func(ctx context.Context, evt sdk.Event) error {
//	    log.Printf("Order created for tenant %s", evt.TenantID)
//	    return nil
//	})
func (eb *EventBus) Subscribe(eventType string, handler EventHandler) error {
	subject := fmt.Sprintf("ora.*.%s", eventType)
	return eb.subscribe(subject, eventType, handler)
}

// SubscribeForTenant registers a handler for events from a specific tenant.
func (eb *EventBus) SubscribeForTenant(tenantID, eventType string, handler EventHandler) error {
	subject := fmt.Sprintf("ora.%s.%s", tenantID, eventType)
	return eb.subscribe(subject, tenantID+":"+eventType, handler)
}

func (eb *EventBus) subscribe(subject, key string, handler EventHandler) error {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	sub, err := eb.conn.Subscribe(subject, func(msg *nats.Msg) {
		var evt Event
		if err := json.Unmarshal(msg.Data, &evt); err != nil {
			eb.logger.Error("unmarshal event", "error", err, "subject", msg.Subject)
			return
		}

		ctx := context.Background()
		ctx = WithTenant(ctx, evt.TenantID)
		if uid, ok := evt.Metadata["user_id"]; ok {
			ctx = WithUser(ctx, uid)
		}
		if rid, ok := evt.Metadata["request_id"]; ok {
			ctx = WithRequestID(ctx, rid)
		}

		if err := handler(ctx, evt); err != nil {
			eb.logger.Error("event handler error",
				"type", evt.Type,
				"tenant", evt.TenantID,
				"error", err,
			)
		}
	})
	if err != nil {
		return fmt.Errorf("subscribe %s: %w", subject, err)
	}

	eb.subs[key] = sub
	eb.logger.Debug("subscribed", "subject", subject)
	return nil
}

// Unsubscribe removes a handler for the given event type.
func (eb *EventBus) Unsubscribe(eventType string) error {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	if sub, ok := eb.subs[eventType]; ok {
		if err := sub.Unsubscribe(); err != nil {
			return err
		}
		delete(eb.subs, eventType)
	}
	return nil
}

// Close drains and closes the NATS connection.
func (eb *EventBus) close() {
	eb.conn.Drain()
}
