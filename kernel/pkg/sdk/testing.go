package sdk

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// TestContext creates a ModuleContext suitable for unit/integration testing.
// It connects to Redis (test DB 15 by default) and provides a mock event bus.
//
// Usage:
//
//	func TestMyModule(t *testing.T) {
//	    ctx := sdk.NewTestContext("mymodule")
//	    defer ctx.Cleanup()
//
//	    mod := &MyModule{}
//	    if err := mod.Init(ctx.ModuleContext()); err != nil {
//	        t.Fatal(err)
//	    }
//
//	    // Make test requests
//	    resp := ctx.Request("GET", "/products", nil)
//	    // ...
//	}
type TestContext struct {
	ctx       *ModuleContext
	redis     *redis.Client
	recorder  *TestEventRecorder
}

// NewTestContext creates a test-ready ModuleContext.
// Redis DB 15 is used by default; set ORA_TEST_REDIS_DB to override.
func NewTestContext(moduleName string) *TestContext {
	redisAddr := envStr("ORA_REDIS_ADDR", "localhost:6379")
	redisDB := envInt("ORA_TEST_REDIS_DB", 15)

	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		DB:   redisDB,
	})

	// Ping
	pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		// If Redis is unavailable, use nil-safe defaults
		return newMockTestContext(moduleName)
	}

	mux := http.NewServeMux()
	router := newRouter(mux)
	cache := newCache(client, moduleName)
	perms := newPermissionManager()
	ui := newUIManager()
	config := newConfigAccessor("http://localhost:8080", "", moduleName)
	recorder := &TestEventRecorder{}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	logger = logger.With("module", moduleName, "test", true)

	mctx := &ModuleContext{
		name:        moduleName,
		logger:      logger,
		router:      router,
		events:      nil, // events handled by recorder
		store:       &Datastore{client: client, module: moduleName},
		cache:       cache,
		config:      config,
		permissions: perms,
		ui:          ui,
		mux:         mux,
	}

	return &TestContext{
		ctx:      mctx,
		redis:    client,
		recorder: recorder,
	}
}

func newMockTestContext(moduleName string) *TestContext {
	mux := http.NewServeMux()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	logger = logger.With("module", moduleName, "test", true)

	return &TestContext{
		ctx: &ModuleContext{
			name:        moduleName,
			logger:      logger,
			router:      newRouter(mux),
			permissions: newPermissionManager(),
			ui:          newUIManager(),
			config:      newConfigAccessor("", "", moduleName),
			mux:         mux,
		},
		recorder: &TestEventRecorder{},
	}
}

// ModuleContext returns the test ModuleContext for passing to Init().
func (tc *TestContext) ModuleContext() *ModuleContext {
	return tc.ctx
}

// Cleanup releases test resources and flushes the test Redis DB.
func (tc *TestContext) Cleanup() {
	if tc.redis != nil {
		tc.redis.FlushDB(context.Background())
		tc.redis.Close()
	}
}

// Mux returns the underlying ServeMux for making test requests with httptest.
func (tc *TestContext) Mux() *http.ServeMux {
	return tc.ctx.mux
}

// SetTenant creates a context with a specific tenant for testing.
func (tc *TestContext) SetTenant(ctx context.Context, tenantID string) context.Context {
	return WithTenant(ctx, tenantID)
}

// ──────────────────────── Test Event Recorder ────────────────────

// TestEventRecorder captures published events for test assertions.
type TestEventRecorder struct {
	Events []Event
}

// Published returns all events of a given type.
func (r *TestEventRecorder) Published(eventType string) []Event {
	var result []Event
	for _, e := range r.Events {
		if e.Type == eventType {
			result = append(result, e)
		}
	}
	return result
}

// HasEvent checks if an event of the given type was published.
func (r *TestEventRecorder) HasEvent(eventType string) bool {
	return len(r.Published(eventType)) > 0
}

// Clear removes all recorded events.
func (r *TestEventRecorder) Clear() {
	r.Events = nil
}
