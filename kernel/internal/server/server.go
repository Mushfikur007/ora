// Package server provides the HTTP server with graceful shutdown for the ORA kernel.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"

	"ora-erp/kernel/internal/auth"
	"ora-erp/kernel/internal/config"
	"ora-erp/kernel/internal/event"
	"ora-erp/kernel/internal/gateway"
	"ora-erp/kernel/internal/module"
	"ora-erp/kernel/internal/observability"
	"ora-erp/kernel/internal/rbac"
	"ora-erp/kernel/internal/store"
	"ora-erp/kernel/internal/tenant"
	"ora-erp/kernel/pkg/sdk"
)

// Server is the ORA kernel HTTP server.
type Server struct {
	httpServer *http.Server
	cfg        *config.Kernel
	logger     *slog.Logger

	// subsystems
	redis      *store.RedisStore
	eventBus   *event.Bus
	metrics    *observability.Metrics

	// in-process modules
	moduleContexts []*sdk.ModuleContext
	loadedModules  []sdk.Module
}

// New creates and wires all kernel subsystems.
func New(cfg *config.Kernel) (*Server, error) {
	// ── Logger ──────────────────────────────────────────────────
	logger := observability.NewLogger(cfg.Log.Level, cfg.Log.Format)
	logger.Info("initializing ORA kernel",
		"host", cfg.Server.Host,
		"port", cfg.Server.Port,
	)

	// ── Redis ───────────────────────────────────────────────────
	redisStore, err := store.New(store.Config{
		Addrs:    cfg.Redis.Addrs,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})
	if err != nil {
		return nil, err
	}
	logger.Info("redis connected", "addrs", cfg.Redis.Addrs)

	// ── NATS Event Bus ──────────────────────────────────────────
	eventBus, err := event.NewBus(event.BusConfig{
		URL:           cfg.NATS.URL,
		Name:          cfg.NATS.Name,
		MaxReconnects: cfg.NATS.MaxReconnects,
		ReconnectWait: cfg.NATS.ReconnectWait,
	}, observability.WithComponent(logger, "event"))
	if err != nil {
		redisStore.Close()
		return nil, err
	}
	logger.Info("nats connected", "url", cfg.NATS.URL)

	// ── Metrics ─────────────────────────────────────────────────
	metrics := observability.NewMetrics(prometheus.DefaultRegisterer)

	// ── Tracing ─────────────────────────────────────────────────
	tracing := observability.NewTracing(observability.WithComponent(logger, "tracing"))

	// ── Auth ────────────────────────────────────────────────────
	jwtMgr := auth.NewJWTManager(auth.JWTConfig{
		Secret:          cfg.Auth.JWTSecret,
		AccessTokenTTL:  cfg.Auth.AccessTokenExpiry,
		RefreshTokenTTL: cfg.Auth.RefreshTokenExpiry,
		Issuer:          "ora-kernel",
	}, redisStore)

	authSvc := auth.NewService(redisStore, jwtMgr)
	authHandler := auth.NewHandler(authSvc)

	// ── RBAC ────────────────────────────────────────────────────
	enforcer := rbac.NewEnforcer(redisStore, observability.WithComponent(logger, "rbac"))
	rbacHandler := rbac.NewHandler(enforcer)

	// ── Tenant ──────────────────────────────────────────────────
	tenantSvc := tenant.NewService(redisStore)
	tenantHandler := tenant.NewHandler(tenantSvc)
	tenantMw := tenant.NewMiddleware(tenantSvc, observability.WithComponent(logger, "tenant"))

	// ── Config Store ────────────────────────────────────────────
	configStore := config.NewStore(redisStore)
	configHandler := config.NewHandler(configStore)

	// ── Module System ───────────────────────────────────────────
	registry := module.NewRegistry(redisStore)
	loader := module.NewLoader(observability.WithComponent(logger, "loader"))
	gwRouter := gateway.NewRouter(redisStore, observability.WithComponent(logger, "gateway"))
	installer := module.NewInstaller(registry, loader, enforcer, eventBus, gwRouter, observability.WithComponent(logger, "installer"))
	moduleHandler := module.NewHandler(installer, registry)

	// ── Gateway ─────────────────────────────────────────────────
	proxy := gateway.NewProxy(gwRouter, observability.WithComponent(logger, "proxy"))
	rateLimiter := gateway.NewRateLimiter(redisStore, observability.WithComponent(logger, "ratelimit"))
	middlewareChain := gateway.NewMiddlewareChain(jwtMgr, enforcer, rateLimiter, proxy, observability.WithComponent(logger, "gateway"))

	// ── System Event Handlers ───────────────────────────────────
	_ = event.NewSystemHandler(eventBus, observability.WithComponent(logger, "system-events"))

	// ── Load persisted routes (for default tenant) ─────────────
	if err := gwRouter.LoadRoutes(context.Background(), "default"); err != nil {
		logger.Warn("failed to load persisted routes", "error", err)
	}

	// ── HTTP Mux ────────────────────────────────────────────────
	mux := http.NewServeMux()

	// Auth middleware helpers
	authMiddleware := auth.Middleware(jwtMgr)
	adminMiddleware := rbac.RequireAnyRole(enforcer, "super_admin")

	// Register kernel HTTP routes.
	authHandler.RegisterRoutes(mux)
	rbacHandler.RegisterRoutes(mux)
	moduleHandler.RegisterRoutes(mux)
	configHandler.RegisterRoutes(mux, authMiddleware, adminMiddleware)
	tenantHandler.RegisterRoutes(mux, authMiddleware, adminMiddleware)

	// Health check
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Check Redis
		if err := redisStore.Client().Ping(r.Context()).Err(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"not_ready","error":"redis unavailable"}`))
			return
		}
		// Check NATS
		if !eventBus.IsConnected() {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"not_ready","error":"nats unavailable"}`))
			return
		}
		w.Write([]byte(`{"status":"ready"}`))
	})

	// Metrics endpoint
	if cfg.Metrics.Enabled {
		mux.Handle("GET "+cfg.Metrics.Path, observability.Handler())
	}

	// Module gateway: proxy all unmatched /api/v* paths
	mux.Handle("/api/", middlewareChain.Handler())

	// ── In-process Addon Modules ────────────────────────────────
	addonModules := sdk.RegisteredModules()
	var moduleContexts []*sdk.ModuleContext
	var loadedModules []sdk.Module

	if len(addonModules) > 0 {
		logger.Info("loading addon modules", "count", len(addonModules))
	}

	for _, mod := range addonModules {
		manifest := mod.Manifest()
		modLogger := observability.WithComponent(logger, "mod:"+manifest.Name)
		modLogger.Info("initializing module",
			"name", manifest.Name,
			"version", manifest.Version,
		)

		mctx, err := sdk.NewModuleContextFromKernel(sdk.KernelServices{
			ModuleName: manifest.Name,
			Logger:     modLogger,
			RedisAddr:  cfg.Redis.Addrs[0],
			RedisPass:  cfg.Redis.Password,
			RedisDB:    cfg.Redis.DB,
			NatsURL:    cfg.NATS.URL,
			KernelURL:  "http://" + cfg.Server.Addr(),
		})
		if err != nil {
			logger.Error("failed to create module context",
				"module", manifest.Name,
				"error", err,
			)
			continue
		}

		if err := mod.Init(mctx); err != nil {
			logger.Error("failed to initialize module",
				"module", manifest.Name,
				"error", err,
			)
			continue
		}

		// Mount module routes under /api/v1/{moduleName}/
		prefix := "/api/v1/" + manifest.Name
		moduleMux := mctx.Mux()
		mux.Handle(prefix+"/", http.StripPrefix(prefix, moduleMux))

		// Register module health + manifest + UI endpoints under kernel API
		mux.HandleFunc("GET /api/v1/modules/"+manifest.Name+"/health", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(fmt.Sprintf(`{"status":"ok","module":%q}`, manifest.Name)))
		})

		// Aggregate UI extensions
		mux.HandleFunc("GET /api/v1/modules/"+manifest.Name+"/ui", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(mctx.UI().Extensions())
		})

		moduleContexts = append(moduleContexts, mctx)
		loadedModules = append(loadedModules, mod)

		modLogger.Info("module loaded",
			"routes", len(mctx.Router().Routes()),
			"permissions", len(mctx.Permissions().All()),
		)
	}

	// Aggregate all UI extensions from all modules
	mux.HandleFunc("GET /api/v1/ui/extensions", func(w http.ResponseWriter, _ *http.Request) {
		allUI := sdk.UIDef{}
		for _, mctx := range moduleContexts {
			ext := mctx.UI().Extensions()
			allUI.MenuItems = append(allUI.MenuItems, ext.MenuItems...)
			allUI.Pages = append(allUI.Pages, ext.Pages...)
			allUI.Dashboards = append(allUI.Dashboards, ext.Dashboards...)
			allUI.Settings = append(allUI.Settings, ext.Settings...)
			allUI.Widgets = append(allUI.Widgets, ext.Widgets...)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(allUI)
	})

	// List loaded addon modules
	mux.HandleFunc("GET /api/v1/addons", func(w http.ResponseWriter, _ *http.Request) {
		type addonInfo struct {
			Name        string   `json:"name"`
			Version     string   `json:"version"`
			Description string   `json:"description"`
			Status      string   `json:"status"`
			Routes      int      `json:"routes"`
			Permissions int      `json:"permissions"`
		}
		var addons []addonInfo
		for _, mod := range loadedModules {
			m := mod.Manifest()
			addons = append(addons, addonInfo{
				Name:        m.Name,
				Version:     m.Version,
				Description: m.Description,
				Status:      "active",
			})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data":    addons,
			"count":   len(addons),
		})
	})

	// ── Compose global middleware ───────────────────────────────
	var handler http.Handler = mux
	handler = tenantMw.Resolve(handler)
	handler = metrics.InstrumentHandler(handler)
	handler = tracing.Middleware(handler)
	handler = recoveryMiddleware(logger)(handler)

	// ── HTTP Server ─────────────────────────────────────────────
	httpServer := &http.Server{
		Addr:         cfg.Server.Addr(),
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return &Server{
		httpServer:     httpServer,
		cfg:            cfg,
		logger:         logger,
		redis:          redisStore,
		eventBus:       eventBus,
		metrics:        metrics,
		moduleContexts: moduleContexts,
		loadedModules:  loadedModules,
	}, nil
}

// Run starts the HTTP server and blocks until a shutdown signal is received.
func (s *Server) Run() error {
	// Graceful shutdown on SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start lifecycle hooks for addon modules.
	for i, mod := range s.loadedModules {
		if lm, ok := mod.(sdk.LifecycleModule); ok {
			if err := lm.Start(ctx); err != nil {
				s.logger.Error("module start hook failed",
					"module", mod.Manifest().Name,
					"error", err,
				)
			}
		}
		_ = i
	}

	// Print loaded modules summary.
	s.logger.Info("─────────────────────────────────────────────")
	s.logger.Info("ORA ERP Server ready",
		"addr", s.httpServer.Addr,
		"addons", len(s.loadedModules),
	)
	for _, mod := range s.loadedModules {
		m := mod.Manifest()
		s.logger.Info("  addon loaded",
			"name", m.Name,
			"version", m.Version,
		)
	}
	s.logger.Info("─────────────────────────────────────────────")

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info("listening", "addr", s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		s.logger.Info("shutdown signal received")
	}

	// Graceful shutdown with timeout.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.Server.ShutdownTimeout)
	defer cancel()

	// Stop addon modules.
	for _, mod := range s.loadedModules {
		if lm, ok := mod.(sdk.LifecycleModule); ok {
			if err := lm.Stop(shutdownCtx); err != nil {
				s.logger.Error("module stop hook failed",
					"module", mod.Manifest().Name,
					"error", err,
				)
			}
		}
	}
	// Close module datastores.
	for _, mctx := range s.moduleContexts {
		mctx.Close()
	}

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		s.logger.Error("http shutdown error", "error", err)
	}

	// Close subsystems.
	s.eventBus.Close()
	s.redis.Close()

	s.logger.Info("kernel stopped")
	return nil
}

// recoveryMiddleware catches panics and returns 500.
func recoveryMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered",
						"error", rec,
						"method", r.Method,
						"path", r.URL.Path,
					)
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
