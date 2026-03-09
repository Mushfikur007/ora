// Package config provides kernel configuration management.
// Config is loaded from environment variables and/or a YAML config file.
// A hierarchical config store (global → tenant → module) is backed by Redis.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Kernel is the top-level kernel configuration.
type Kernel struct {
	Server   ServerConfig   `json:"server"`
	Redis    RedisConfig    `json:"redis"`
	NATS     NATSConfig     `json:"nats"`
	Auth     AuthConfig     `json:"auth"`
	Gateway  GatewayConfig  `json:"gateway"`
	Log      LogConfig      `json:"log"`
	Metrics  MetricsConfig  `json:"metrics"`
	Tracing  TracingConfig  `json:"tracing"`
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Host            string        `json:"host"`
	Port            int           `json:"port"`
	ReadTimeout     time.Duration `json:"read_timeout"`
	WriteTimeout    time.Duration `json:"write_timeout"`
	IdleTimeout     time.Duration `json:"idle_timeout"`
	ShutdownTimeout time.Duration `json:"shutdown_timeout"`
}

// RedisConfig matches the store.Config shape.
type RedisConfig struct {
	Addrs    []string `json:"addrs"`
	Password string   `json:"password"`
	DB       int      `json:"db"`
	PoolSize int      `json:"pool_size"`
}

// NATSConfig holds NATS connection settings.
type NATSConfig struct {
	URL           string        `json:"url"`
	Name          string        `json:"name"`
	MaxReconnects int           `json:"max_reconnects"`
	ReconnectWait time.Duration `json:"reconnect_wait"`
}

// AuthConfig holds JWT and auth settings.
type AuthConfig struct {
	JWTSecret          string        `json:"jwt_secret"`
	AccessTokenExpiry  time.Duration `json:"access_token_expiry"`
	RefreshTokenExpiry time.Duration `json:"refresh_token_expiry"`
	BcryptCost         int           `json:"bcrypt_cost"`
	MaxLoginAttempts   int           `json:"max_login_attempts"`
	LockoutDuration    time.Duration `json:"lockout_duration"`
}

// GatewayConfig holds API gateway settings.
type GatewayConfig struct {
	RateLimitWindow time.Duration `json:"rate_limit_window"`
	RateLimitMax    int64         `json:"rate_limit_max"`
	CORSOrigins     []string      `json:"cors_origins"`
}

// LogConfig holds structured logging settings.
type LogConfig struct {
	Level  string `json:"level"`  // debug, info, warn, error
	Format string `json:"format"` // json, text
}

// MetricsConfig holds Prometheus settings.
type MetricsConfig struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
}

// TracingConfig holds OpenTelemetry settings.
type TracingConfig struct {
	Enabled    bool    `json:"enabled"`
	Endpoint   string  `json:"endpoint"`
	SampleRate float64 `json:"sample_rate"`
	ServiceName string `json:"service_name"`
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Kernel {
	cfg := &Kernel{
		Server: ServerConfig{
			Host:            envStr("ORA_HOST", "0.0.0.0"),
			Port:            envInt("ORA_PORT", 8080),
			ReadTimeout:     envDur("ORA_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    envDur("ORA_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:     envDur("ORA_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout: envDur("ORA_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Redis: RedisConfig{
			Addrs:    envSlice("ORA_REDIS_ADDRS", []string{"localhost:6379"}),
			Password: envStr("ORA_REDIS_PASSWORD", ""),
			DB:       envInt("ORA_REDIS_DB", 0),
			PoolSize: envInt("ORA_REDIS_POOL_SIZE", 100),
		},
		NATS: NATSConfig{
			URL:           envStr("ORA_NATS_URL", "nats://localhost:4222"),
			Name:          envStr("ORA_NATS_NAME", "ora-kernel"),
			MaxReconnects: envInt("ORA_NATS_MAX_RECONNECTS", 60),
			ReconnectWait: envDur("ORA_NATS_RECONNECT_WAIT", 2*time.Second),
		},
		Auth: AuthConfig{
			JWTSecret:          envStr("ORA_JWT_SECRET", "change-me-in-production"),
			AccessTokenExpiry:  envDur("ORA_JWT_ACCESS_EXPIRY", 15*time.Minute),
			RefreshTokenExpiry: envDur("ORA_JWT_REFRESH_EXPIRY", 7*24*time.Hour),
			BcryptCost:         envInt("ORA_BCRYPT_COST", 12),
			MaxLoginAttempts:   envInt("ORA_MAX_LOGIN_ATTEMPTS", 5),
			LockoutDuration:    envDur("ORA_LOCKOUT_DURATION", 15*time.Minute),
		},
		Gateway: GatewayConfig{
			RateLimitWindow: envDur("ORA_RATE_LIMIT_WINDOW", time.Minute),
			RateLimitMax:    int64(envInt("ORA_RATE_LIMIT_MAX", 100)),
			CORSOrigins:     envSlice("ORA_CORS_ORIGINS", []string{"*"}),
		},
		Log: LogConfig{
			Level:  envStr("ORA_LOG_LEVEL", "info"),
			Format: envStr("ORA_LOG_FORMAT", "json"),
		},
		Metrics: MetricsConfig{
			Enabled: envBool("ORA_METRICS_ENABLED", true),
			Path:    envStr("ORA_METRICS_PATH", "/metrics"),
		},
		Tracing: TracingConfig{
			Enabled:     envBool("ORA_TRACING_ENABLED", false),
			Endpoint:    envStr("ORA_TRACING_ENDPOINT", "localhost:4317"),
			SampleRate:  envFloat("ORA_TRACING_SAMPLE_RATE", 0.1),
			ServiceName: envStr("ORA_TRACING_SERVICE_NAME", "ora-kernel"),
		},
	}
	return cfg
}

// Addr returns host:port.
func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

// ──────────────────────── environment helpers ────────────────────────

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func envFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

func envDur(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func envSlice(key string, def []string) []string {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				out = append(out, s)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return def
}
