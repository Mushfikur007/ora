package src

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
)

// Server is the ORA kernel HTTP server.
type Server struct {
	httpServer *http.Server
	router     chi.Router
	cfg        *Config
	logger     *slog.Logger

	// Subsystems
	DB     *DB
	Cache  *Cache
	Events *EventBus
	Auth   *Auth
	Loader *ModuleLoader
	Views  *ViewRegistry
	Menus  *MenuRegistry
	Access *AccessRegistry
}

// NewServer creates and wires all kernel subsystems.
func NewServer(cfg *Config) (*Server, error) {
	// ── Logger ──────────────────────────────────────────────────
	level := slog.LevelInfo
	switch cfg.Log.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

	logger.Info("initializing ORA kernel")

	// ── CockroachDB ─────────────────────────────────────────────
	db, err := NewDB(cfg.Database, logger)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}

	// ── Redis Cache ─────────────────────────────────────────────
	cache, err := NewCache(cfg.Redis, logger)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("cache: %w", err)
	}

	// ── NATS Event Bus ──────────────────────────────────────────
	events, err := NewEventBus(cfg.NATS, logger)
	if err != nil {
		cache.Close()
		db.Close()
		return nil, fmt.Errorf("event bus: %w", err)
	}

	// ── Auth ────────────────────────────────────────────────────
	auth := NewAuth(db, cache, cfg.Auth, logger)

	// ── Chi Router ──────────────────────────────────────────────
	router := NewRouter(cfg.Gateway)

	// ── Registries ──────────────────────────────────────────────
	viewReg := NewViewRegistry()
	menuReg := NewMenuRegistry()
	accessReg := NewAccessRegistry()

	// Health endpoints
	RegisterHealthRoutes(router, db, cache, events)

	// Auth endpoints
	RegisterAuthRoutes(router, auth)

	// View + Menu endpoints
	RegisterViewRoutes(router, viewReg)
	RegisterMenuRoutes(router, menuReg)

	// Access rules table
	ctx := context.Background()
	if err := CreateAccessRulesTable(ctx, db); err != nil {
		events.Close()
		cache.Close()
		db.Close()
		return nil, fmt.Errorf("access rules table: %w", err)
	}

	// ── Module Loader ───────────────────────────────────────────
	loader := NewModuleLoader(ModuleServices{
		DB:     db,
		Cache:  cache,
		Events: events,
		Auth:   auth,
		Logger: logger,
		Views:  viewReg,
		Menus:  menuReg,
		Access: accessReg,
	}, logger)

	srv := &Server{
		httpServer: &http.Server{
			Addr:         cfg.Server.Addr(),
			Handler:      router,
			ReadTimeout:  cfg.Server.ReadTimeout,
			WriteTimeout: cfg.Server.WriteTimeout,
		},
		router: router,
		cfg:    cfg,
		logger: logger,
		DB:     db,
		Cache:  cache,
		Events: events,
		Auth:   auth,
		Loader: loader,
		Views:  viewReg,
		Menus:  menuReg,
		Access: accessReg,
	}

	return srv, nil
}

// Router returns the Chi router for mounting additional routes.
func (s *Server) Router() chi.Router { return s.router }

// RegisterModules adds modules to the loader (call before Run).
func (s *Server) RegisterModules(mods ...Module) {
	s.Loader.Register(mods...)
}

// Run initializes all modules and starts the HTTP server with graceful shutdown.
func (s *Server) Run() error {
	// Initialize all registered modules and mount their routes.
	if err := s.Loader.InitAll(s.router); err != nil {
		return fmt.Errorf("module init: %w", err)
	}

	// Graceful shutdown.
	errCh := make(chan error, 1)
	go func() {
		s.logger.Info("http server starting", "addr", s.cfg.Server.Addr())
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	// Wait for interrupt.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		s.logger.Info("shutting down", "signal", sig.String())
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	}

	// Shutdown with timeout.
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("http shutdown error", "error", err)
	}

	// Close subsystems.
	s.Events.Close()
	_ = s.Cache.Close()
	_ = s.DB.Close()

	s.logger.Info("server stopped")
	return nil
}
