package gateway

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"ora-erp/kernel/internal/store"
)

// RateLimiter implements a sliding-window rate limiter backed by Redis sorted sets.
type RateLimiter struct {
	store  *store.RedisStore
	logger *slog.Logger
	sha    string // cached Lua script SHA
}

// NewRateLimiter creates a RateLimiter.
func NewRateLimiter(s *store.RedisStore, logger *slog.Logger) *RateLimiter {
	rl := &RateLimiter{store: s, logger: logger}
	rl.loadScript()
	return rl
}

// rateLimitScript is the Lua script for atomic sliding window rate limiting.
const rateLimitScript = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]

-- Remove entries outside the window
redis.call('ZREMRANGEBYSCORE', key, 0, now - window)

-- Count remaining entries
local count = redis.call('ZCARD', key)

if count >= limit then
    return 0  -- rate limited
end

-- Add current request
redis.call('ZADD', key, now, member)

-- Set expiry on the key
redis.call('PEXPIRE', key, window)

return 1  -- allowed
`

func (rl *RateLimiter) loadScript() {
	ctx := context.Background()
	sha, err := rl.store.ScriptLoad(ctx, rateLimitScript)
	if err != nil {
		rl.logger.Warn("failed to load rate limit script, will use EVAL", "error", err)
		return
	}
	rl.sha = sha
}

// Allow checks if a request is within the rate limit.
//
// Parameters:
//   - tenantID: tenant identifier
//   - endpoint: the API endpoint being accessed
//   - limit:    maximum requests per window
//   - window:   time window duration
//
// Returns true if allowed, false if rate-limited.
func (rl *RateLimiter) Allow(ctx context.Context, tenantID, endpoint string, limit int, window time.Duration) (bool, error) {
	endpointHash := hashEndpoint(endpoint)
	key := store.KeyRateLimit(tenantID, endpointHash)

	now := time.Now().UnixMilli()
	windowMs := window.Milliseconds()
	member := fmt.Sprintf("%d:%s", now, endpointHash[:8])

	var result *redis.Cmd
	if rl.sha != "" {
		result = rl.store.EvalSHA(ctx, rl.sha,
			[]string{key},
			now, windowMs, limit, member,
		)
	} else {
		result = rl.store.Eval(ctx, rateLimitScript,
			[]string{key},
			now, windowMs, limit, member,
		)
	}

	val, err := result.Int64()
	if err != nil {
		return true, fmt.Errorf("rate limit check: %w", err) // fail open
	}

	allowed := val == 1
	if !allowed {
		rl.logger.Debug("rate limited",
			"tenant", tenantID,
			"endpoint", endpoint,
			"limit", limit,
			"window", window.String(),
		)
	}

	return allowed, nil
}

// RemainingRequests returns how many requests are left in the current window.
func (rl *RateLimiter) RemainingRequests(ctx context.Context, tenantID, endpoint string, limit int, window time.Duration) (int, error) {
	endpointHash := hashEndpoint(endpoint)
	key := store.KeyRateLimit(tenantID, endpointHash)

	now := time.Now().UnixMilli()
	windowStart := strconv.FormatInt(now-window.Milliseconds(), 10)

	// Remove expired and count.
	rl.store.ZRemRangeByScore(ctx, key, "0", windowStart)
	count, err := rl.store.ZCard(ctx, key)
	if err != nil {
		return limit, err
	}

	remaining := limit - int(count)
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}

func hashEndpoint(endpoint string) string {
	h := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(h[:8])
}
