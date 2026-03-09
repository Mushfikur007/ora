// Package store provides a Redis client abstraction for the ORA kernel.
package store

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore wraps go-redis with connection pooling and convenience methods.
type RedisStore struct {
	client redis.UniversalClient
}

// Config holds Redis connection parameters.
type Config struct {
	Addrs    []string // single-node or cluster addresses
	Password string
	DB       int
	PoolSize int
}

// New creates a RedisStore. If len(Addrs)>1, cluster mode is used.
func New(cfg Config) (*RedisStore, error) {
	if cfg.PoolSize == 0 {
		cfg.PoolSize = 100
	}

	var client redis.UniversalClient

	if len(cfg.Addrs) > 1 {
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:        cfg.Addrs,
			Password:     cfg.Password,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: 10,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
		})
	} else {
		addr := "localhost:6379"
		if len(cfg.Addrs) == 1 {
			addr = cfg.Addrs[0]
		}
		client = redis.NewClient(&redis.Options{
			Addr:         addr,
			Password:     cfg.Password,
			DB:           cfg.DB,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: 10,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &RedisStore{client: client}, nil
}

// Client returns the underlying redis client for advanced operations.
func (s *RedisStore) Client() redis.UniversalClient { return s.client }

// Close gracefully closes the connection pool.
func (s *RedisStore) Close() error { return s.client.Close() }

// ──────────────────────── String operations ──────────────────────────

func (s *RedisStore) Get(ctx context.Context, key string) (string, error) {
	return s.client.Get(ctx, key).Result()
}

func (s *RedisStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s *RedisStore) Del(ctx context.Context, keys ...string) error {
	return s.client.Del(ctx, keys...).Err()
}

func (s *RedisStore) Exists(ctx context.Context, key string) (bool, error) {
	n, err := s.client.Exists(ctx, key).Result()
	return n > 0, err
}

func (s *RedisStore) SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	return s.client.SetNX(ctx, key, value, ttl).Result()
}

func (s *RedisStore) Incr(ctx context.Context, key string) (int64, error) {
	return s.client.Incr(ctx, key).Result()
}

func (s *RedisStore) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return s.client.Expire(ctx, key, ttl).Err()
}

// ──────────────────────── Hash operations ────────────────────────────

func (s *RedisStore) HSet(ctx context.Context, key string, fields map[string]interface{}) error {
	return s.client.HSet(ctx, key, fields).Err()
}

func (s *RedisStore) HGet(ctx context.Context, key, field string) (string, error) {
	return s.client.HGet(ctx, key, field).Result()
}

func (s *RedisStore) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return s.client.HGetAll(ctx, key).Result()
}

func (s *RedisStore) HDel(ctx context.Context, key string, fields ...string) error {
	return s.client.HDel(ctx, key, fields...).Err()
}

func (s *RedisStore) HExists(ctx context.Context, key, field string) (bool, error) {
	return s.client.HExists(ctx, key, field).Result()
}

// ──────────────────────── Set operations ─────────────────────────────

func (s *RedisStore) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return s.client.SAdd(ctx, key, members...).Err()
}

func (s *RedisStore) SRem(ctx context.Context, key string, members ...interface{}) error {
	return s.client.SRem(ctx, key, members...).Err()
}

func (s *RedisStore) SMembers(ctx context.Context, key string) ([]string, error) {
	return s.client.SMembers(ctx, key).Result()
}

func (s *RedisStore) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return s.client.SIsMember(ctx, key, member).Result()
}

// ──────────────────────── Sorted-set operations ──────────────────────

func (s *RedisStore) ZAdd(ctx context.Context, key string, members ...redis.Z) error {
	return s.client.ZAdd(ctx, key, members...).Err()
}

func (s *RedisStore) ZRangeByScore(ctx context.Context, key string, opt *redis.ZRangeBy) ([]string, error) {
	return s.client.ZRangeByScore(ctx, key, opt).Result()
}

func (s *RedisStore) ZRemRangeByScore(ctx context.Context, key, min, max string) error {
	return s.client.ZRemRangeByScore(ctx, key, min, max).Err()
}

func (s *RedisStore) ZCard(ctx context.Context, key string) (int64, error) {
	return s.client.ZCard(ctx, key).Result()
}

// ──────────────────────── Pipelining ─────────────────────────────────

// Pipeline returns a redis.Pipeliner for batching commands.
func (s *RedisStore) Pipeline() redis.Pipeliner {
	return s.client.Pipeline()
}

// ──────────────────────── Lua scripting ──────────────────────────────

// Eval runs an ad-hoc Lua script.
func (s *RedisStore) Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	return s.client.Eval(ctx, script, keys, args...)
}

// EvalSHA runs a cached Lua script by SHA.
func (s *RedisStore) EvalSHA(ctx context.Context, sha string, keys []string, args ...interface{}) *redis.Cmd {
	return s.client.EvalSha(ctx, sha, keys, args...)
}

// ScriptLoad loads a script and returns its SHA.
func (s *RedisStore) ScriptLoad(ctx context.Context, script string) (string, error) {
	return s.client.ScriptLoad(ctx, script).Result()
}
