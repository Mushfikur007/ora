package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Module is the interface that all ERP modules must implement.
//
// A minimal module:
//
//	type InventoryModule struct{}
//
//	func (m *InventoryModule) Manifest() sdk.Manifest {
//	    return sdk.Manifest{Name: "inventory", Version: "1.0.0", Description: "Inventory management"}
//	}
//
//	func (m *InventoryModule) Init(ctx *sdk.ModuleContext) error {
//	    ctx.Router().GET("/products", m.ListProducts)
//	    ctx.Events().Subscribe("order.created", m.OnOrderCreated)
//	    ctx.UI().AddMenuItem(sdk.MenuItem{Label: "Inventory", Icon: "package", Path: "/inventory"})
//	    return nil
//	}
//
// Run it:
//
//	func main() { sdk.Run(&InventoryModule{}) }
type Module interface {
	// Manifest returns the module's identity and declared capabilities.
	Manifest() Manifest

	// Init is called once during startup. Register routes, events,
	// permissions, and UI extensions here.
	Init(ctx *ModuleContext) error
}

// LifecycleModule optionally adds start/stop hooks.
type LifecycleModule interface {
	Module
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Run is the single entry point for any ORA module.
// It reads environment configuration, connects to Redis and NATS,
// initializes the module, starts the HTTP server, and blocks until shutdown.
//
// Usage:
//
//	func main() {
//	    sdk.Run(&MyModule{})
//	}
func Run(mod Module) {
	if err := run(mod); err != nil {
		fmt.Fprintf(os.Stderr, "module error: %v\n", err)
		os.Exit(1)
	}
}

func run(mod Module) error {
	manifest := mod.Manifest()
	if manifest.Name == "" {
		return errors.New("module name is required")
	}

	// ── Read environment ────────────────────────────────────────
	port := envInt("ORA_MODULE_PORT", 9000)
	redisAddr := envStr("ORA_REDIS_ADDR", "localhost:6379")
	redisPassword := envStr("ORA_REDIS_PASSWORD", "")
	redisDB := envInt("ORA_REDIS_DB", 0)
	natsURL := envStr("ORA_NATS_URL", "nats://localhost:4222")
	kernelURL := envStr("ORA_KERNEL_URL", "http://localhost:8080")
	moduleToken := envStr("ORA_MODULE_TOKEN", "")
	logLevel := envStr("ORA_LOG_LEVEL", "info")

	// ── Logger ──────────────────────────────────────────────────
	logger := newModuleLogger(manifest.Name, manifest.Version, logLevel)
	logger.Info("starting module",
		"name", manifest.Name,
		"version", manifest.Version,
		"port", port,
	)

	// ── Datastore (Redis) ───────────────────────────────────────
	store, err := newDatastore(redisAddr, redisPassword, redisDB, manifest.Name)
	if err != nil {
		return fmt.Errorf("datastore: %w", err)
	}
	defer store.close()
	logger.Info("redis connected", "addr", redisAddr)

	// ── Event Bus (NATS) ────────────────────────────────────────
	events, err := newEventBus(natsURL, manifest.Name, logger)
	if err != nil {
		return fmt.Errorf("event bus: %w", err)
	}
	defer events.close()
	logger.Info("nats connected", "url", natsURL)

	// ── Build module context ────────────────────────────────────
	mux := http.NewServeMux()
	router := newRouter(mux)
	cache := newCache(store.Client(), manifest.Name)
	config := newConfigAccessor(kernelURL, moduleToken, manifest.Name)
	perms := newPermissionManager()
	ui := newUIManager()

	mctx := &ModuleContext{
		name:        manifest.Name,
		logger:      logger,
		router:      router,
		events:      events,
		store:       store,
		cache:       cache,
		config:      config,
		permissions: perms,
		ui:          ui,
		mux:         mux,
	}

	// ── Initialize the module ───────────────────────────────────
	if err := mod.Init(mctx); err != nil {
		return fmt.Errorf("module init: %w", err)
	}

	// ── Register built-in endpoints ─────────────────────────────
	registerSystemRoutes(mux, manifest, mctx)

	// ── Lifecycle start hook ────────────────────────────────────
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if lm, ok := mod.(LifecycleModule); ok {
		if err := lm.Start(ctx); err != nil {
			return fmt.Errorf("module start: %w", err)
		}
	}

	// ── Compose handler ─────────────────────────────────────────
	var handler http.Handler = mux
	handler = InjectContextMiddleware(handler)
	handler = LoggingMiddleware(logger)(handler)
	handler = RecoveryMiddleware(logger)(handler)

	// ── Start HTTP server ───────────────────────────────────────
	addr := fmt.Sprintf(":%d", port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("module listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	// ── Wait for shutdown ───────────────────────────────────────
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Lifecycle stop hook
	if lm, ok := mod.(LifecycleModule); ok {
		if err := lm.Stop(shutdownCtx); err != nil {
			logger.Error("module stop error", "error", err)
		}
	}

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http shutdown error", "error", err)
	}

	logger.Info("module stopped")
	return nil
}

// registerSystemRoutes adds framework-level endpoints to every module.
func registerSystemRoutes(mux *http.ServeMux, manifest Manifest, mctx *ModuleContext) {
	// Health check — used by the kernel loader to verify the module is alive.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"module": manifest.Name,
		})
	})

	// Manifest — allows the kernel to introspect the module.
	mux.HandleFunc("GET /manifest", func(w http.ResponseWriter, _ *http.Request) {
		// Enrich manifest with runtime-collected data
		m := manifest
		m.Routes = mctx.router.Routes()
		m.Permissions = permNames(mctx.permissions.All())
		m.UI = mctx.ui.Extensions()
		WriteJSON(w, http.StatusOK, m)
	})

	// UI extensions — consumed by the frontend to build navigation/pages.
	mux.HandleFunc("GET /ui/extensions", func(w http.ResponseWriter, _ *http.Request) {
		ext := mctx.ui.Extensions()
		WriteJSON(w, http.StatusOK, ext)
	})

	// Permissions list — consumed by the kernel RBAC system.
	mux.HandleFunc("GET /permissions", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, mctx.permissions.All())
	})
}

func permNames(defs []PermissionDef) []string {
	names := make([]string, len(defs))
	for i, d := range defs {
		names[i] = d.Name
	}
	return names
}

// ──────────────────────── Logger ─────────────────────────────────

func newModuleLogger(name, version, level string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     lvl,
		AddSource: lvl == slog.LevelDebug,
	})

	return slog.New(handler).With("module", name, "version", version)
}

// ──────────────────────── Env helpers ────────────────────────────

func envStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// ──────────────────────── Kernel client ──────────────────────────

// KernelClient provides HTTP access to the kernel API.
// Used internally by the SDK and available to modules for advanced operations.
type KernelClient struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// NewKernelClient creates a kernel client from environment variables.
func NewKernelClient() *KernelClient {
	return &KernelClient{
		BaseURL:    envStr("ORA_KERNEL_URL", "http://localhost:8080"),
		Token:      envStr("ORA_MODULE_TOKEN", ""),
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// Get performs a GET request to the kernel.
func (c *KernelClient) Get(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return c.HTTPClient.Do(req)
}

// Post performs a POST request to the kernel with a JSON body.
func (c *KernelClient) Post(ctx context.Context, path string, body interface{}) (*http.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return c.HTTPClient.Do(req)
}
