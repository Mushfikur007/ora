package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrNotFound is returned when a key or entity does not exist.
var ErrNotFound = errors.New("not found")

// Repository provides generic CRUD for hash-backed entities in Redis.
type Repository[T any] struct {
	store     *RedisStore
	keyFunc   func(id string) string   // generates the entity key
	indexFunc func(entity *T) []string  // optional: returns index keys to maintain (SET membership)
}

// NewRepository creates a typed repository.
// keyFunc converts an entity ID into its Redis key.
// indexFunc (optional) returns SET keys that should contain the entity ID.
func NewRepository[T any](store *RedisStore, keyFunc func(string) string, indexFunc func(*T) []string) *Repository[T] {
	return &Repository[T]{store: store, keyFunc: keyFunc, indexFunc: indexFunc}
}

// Save stores an entity as a JSON-encoded hash field.
func (r *Repository[T]) Save(ctx context.Context, id string, entity *T) error {
	data, err := json.Marshal(entity)
	if err != nil {
		return fmt.Errorf("marshal entity: %w", err)
	}

	key := r.keyFunc(id)
	pipe := r.store.Pipeline()
	pipe.Set(ctx, key, string(data), 0)

	if r.indexFunc != nil {
		for _, idx := range r.indexFunc(entity) {
			pipe.SAdd(ctx, idx, id)
		}
	}

	_, err = pipe.Exec(ctx)
	return err
}

// SaveWithTTL stores an entity with an expiry.
func (r *Repository[T]) SaveWithTTL(ctx context.Context, id string, entity *T, ttl time.Duration) error {
	data, err := json.Marshal(entity)
	if err != nil {
		return fmt.Errorf("marshal entity: %w", err)
	}

	key := r.keyFunc(id)
	pipe := r.store.Pipeline()
	pipe.Set(ctx, key, string(data), ttl)

	if r.indexFunc != nil {
		for _, idx := range r.indexFunc(entity) {
			pipe.SAdd(ctx, idx, id)
		}
	}

	_, err = pipe.Exec(ctx)
	return err
}

// Get retrieves an entity by ID.
func (r *Repository[T]) Get(ctx context.Context, id string) (*T, error) {
	key := r.keyFunc(id)
	data, err := r.store.Get(ctx, key)
	if errors.Is(err, redis.Nil) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", key, err)
	}

	var entity T
	if err := json.Unmarshal([]byte(data), &entity); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	return &entity, nil
}

// Delete removes an entity and cleans up index entries.
func (r *Repository[T]) Delete(ctx context.Context, id string) error {
	// If we have an index function, load the entity first to remove from indexes
	if r.indexFunc != nil {
		entity, err := r.Get(ctx, id)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if entity != nil {
			pipe := r.store.Pipeline()
			pipe.Del(ctx, r.keyFunc(id))
			for _, idx := range r.indexFunc(entity) {
				pipe.SRem(ctx, idx, id)
			}
			_, err = pipe.Exec(ctx)
			return err
		}
	}
	return r.store.Del(ctx, r.keyFunc(id))
}

// Exists checks if an entity exists.
func (r *Repository[T]) Exists(ctx context.Context, id string) (bool, error) {
	return r.store.Exists(ctx, r.keyFunc(id))
}

// ListByIndex returns all entity IDs from an index set, then loads them.
func (r *Repository[T]) ListByIndex(ctx context.Context, indexKey string) ([]*T, error) {
	ids, err := r.store.SMembers(ctx, indexKey)
	if err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return []*T{}, nil
	}

	// Pipeline all GETs
	pipe := r.store.Pipeline()
	cmds := make([]*redis.StringCmd, len(ids))
	for i, id := range ids {
		cmds[i] = pipe.Get(ctx, r.keyFunc(id))
	}
	_, err = pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}

	results := make([]*T, 0, len(ids))
	for _, cmd := range cmds {
		data, err := cmd.Result()
		if errors.Is(err, redis.Nil) {
			continue
		}
		if err != nil {
			continue
		}
		var entity T
		if err := json.Unmarshal([]byte(data), &entity); err != nil {
			continue
		}
		results = append(results, &entity)
	}
	return results, nil
}
