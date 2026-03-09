package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Datastore provides tenant-scoped data access backed by Redis.
// All keys are automatically namespaced by module and tenant.
//
// Usage:
//
//	products := ctx.Store().ForTenant(tenantID).Collection("products")
//	products.Set(ctx, "p1", product)
//	products.Get(ctx, "p1", &product)
type Datastore struct {
	client *redis.Client
	module string
}

// newDatastore creates a Datastore connected to Redis.
func newDatastore(redisAddr, password string, db int, module string) (*Datastore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     password,
		DB:           db,
		PoolSize:     50,
		MinIdleConns: 5,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &Datastore{client: client, module: module}, nil
}

// ForTenant returns a tenant-scoped store.
func (d *Datastore) ForTenant(tenantID string) *TenantStore {
	return &TenantStore{
		client:   d.client,
		module:   d.module,
		tenantID: tenantID,
	}
}

// ForContext returns a tenant-scoped store using the tenant from context.
func (d *Datastore) ForContext(ctx context.Context) *TenantStore {
	return d.ForTenant(TenantFromContext(ctx))
}

// Client returns the raw Redis client for advanced operations.
func (d *Datastore) Client() *redis.Client {
	return d.client
}

func (d *Datastore) close() {
	d.client.Close()
}

// ──────────────────────── TenantStore ────────────────────────────

// TenantStore provides data access scoped to a specific tenant.
type TenantStore struct {
	client   *redis.Client
	module   string
	tenantID string
}

// Collection returns a named collection within this tenant scope.
// Think of it like a table or document collection.
func (ts *TenantStore) Collection(name string) *Collection {
	return &Collection{
		client: ts.client,
		prefix: fmt.Sprintf("mod:%s:%s:%s", ts.module, ts.tenantID, name),
	}
}

// ──────────────────────── Collection ─────────────────────────────

// Collection provides CRUD operations on a named set of records.
// Keys: mod:{module}:{tenant}:{collection}:{id}
type Collection struct {
	client *redis.Client
	prefix string
}

func (c *Collection) key(id string) string {
	return c.prefix + ":" + id
}

func (c *Collection) indexKey() string {
	return c.prefix + ":_idx"
}

// Set stores a value in the collection. The value is JSON-serialized.
func (c *Collection) Set(ctx context.Context, id string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	pipe := c.client.Pipeline()
	pipe.Set(ctx, c.key(id), data, 0)
	pipe.SAdd(ctx, c.indexKey(), id)
	_, err = pipe.Exec(ctx)
	return err
}

// SetWithTTL stores a value with a time-to-live.
func (c *Collection) SetWithTTL(ctx context.Context, id string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	pipe := c.client.Pipeline()
	pipe.Set(ctx, c.key(id), data, ttl)
	pipe.SAdd(ctx, c.indexKey(), id)
	_, err = pipe.Exec(ctx)
	return err
}

// Get retrieves a value by ID and deserializes it into dest.
func (c *Collection) Get(ctx context.Context, id string, dest interface{}) error {
	data, err := c.client.Get(ctx, c.key(id)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return ErrNotFound
		}
		return err
	}
	return json.Unmarshal(data, dest)
}

// Exists checks if a record exists.
func (c *Collection) Exists(ctx context.Context, id string) (bool, error) {
	n, err := c.client.Exists(ctx, c.key(id)).Result()
	return n > 0, err
}

// Delete removes a record by ID.
func (c *Collection) Delete(ctx context.Context, id string) error {
	pipe := c.client.Pipeline()
	pipe.Del(ctx, c.key(id))
	pipe.SRem(ctx, c.indexKey(), id)
	_, err := pipe.Exec(ctx)
	return err
}

// List returns all record IDs in the collection.
func (c *Collection) List(ctx context.Context) ([]string, error) {
	return c.client.SMembers(ctx, c.indexKey()).Result()
}

// GetAll retrieves all records in the collection.
func (c *Collection) GetAll(ctx context.Context, factory func() interface{}) ([]interface{}, error) {
	ids, err := c.List(ctx)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []interface{}{}, nil
	}

	// Pipelined batch fetch
	pipe := c.client.Pipeline()
	cmds := make([]*redis.StringCmd, len(ids))
	for i, id := range ids {
		cmds[i] = pipe.Get(ctx, c.key(id))
	}
	_, err = pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	results := make([]interface{}, 0, len(ids))
	for _, cmd := range cmds {
		data, err := cmd.Bytes()
		if err != nil {
			continue
		}
		item := factory()
		if err := json.Unmarshal(data, item); err != nil {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}

// Count returns the number of records in the collection.
func (c *Collection) Count(ctx context.Context) (int64, error) {
	return c.client.SCard(ctx, c.indexKey()).Result()
}

// ──────────────────────── Errors ─────────────────────────────────

// ErrNotFound is returned when a record is not found.
var ErrNotFound = fmt.Errorf("record not found")
