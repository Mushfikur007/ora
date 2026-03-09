package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache provides a simple key-value cache backed by Redis.
// Keys are automatically namespaced by module to prevent collisions.
type Cache struct {
	client *redis.Client
	module string
}

// newCache creates a Cache sharing the same Redis connection.
func newCache(client *redis.Client, module string) *Cache {
	return &Cache{client: client, module: module}
}

func (c *Cache) key(k string) string {
	return fmt.Sprintf("cache:%s:%s", c.module, k)
}

// Set stores a value with a TTL. Pass 0 for no expiration.
func (c *Cache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return c.client.Set(ctx, c.key(key), data, ttl).Err()
}

// Get retrieves a cached value and deserializes into dest.
// Returns ErrCacheMiss if the key does not exist.
func (c *Cache) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := c.client.Get(ctx, c.key(key)).Bytes()
	if err == redis.Nil {
		return ErrCacheMiss
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Delete removes a cached value.
func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, c.key(key)).Err()
}

// Exists checks if a key exists in the cache.
func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, c.key(key)).Result()
	return n > 0, err
}

// GetOrSet retrieves from cache; on miss, calls fn to compute the value,
// stores it, and returns it. This is the cache-aside pattern.
func (c *Cache) GetOrSet(ctx context.Context, key string, dest interface{}, ttl time.Duration, fn func() (interface{}, error)) error {
	err := c.Get(ctx, key, dest)
	if err == nil {
		return nil // cache hit
	}
	if err != ErrCacheMiss {
		return err // real error
	}

	// Cache miss — compute value.
	val, err := fn()
	if err != nil {
		return err
	}

	// Store in cache.
	if err := c.Set(ctx, key, val, ttl); err != nil {
		return err
	}

	// Deserialize into dest.
	data, _ := json.Marshal(val)
	return json.Unmarshal(data, dest)
}

// Increment atomically increments a counter.
func (c *Cache) Increment(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, c.key(key)).Result()
}

// ErrCacheMiss indicates a cache miss.
var ErrCacheMiss = fmt.Errorf("cache miss")
