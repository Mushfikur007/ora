// Package src contains the ORA ERP kernel internals.
// No ORM. No reflection. Raw SQL + binary events + Chi router.
package src

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the top-level kernel configuration.
type Config struct {
	Server   ServerConfig
	Database DBConfig
	Redis    RedisConfig
	NATS     NATSConfig
	Auth     AuthConfig
	Gateway  GatewayConfig
	Log      LogConfig
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// Addr returns host:port.
func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

// DBConfig holds CockroachDB connection settings.
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int
	MinConns int
}

// DSN returns the PostgreSQL-compatible connection string.
func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgresql://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.DBName, d.SSLMode,
	)
}

// RedisConfig holds Redis cache settings.
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	PoolSize int
}

// NATSConfig holds NATS event bus settings.
type NATSConfig struct {
	URL           string
	Name          string
	MaxReconnects int
	ReconnectWait time.Duration
}

// AuthConfig holds JWT settings.
type AuthConfig struct {
	JWTSecret          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
	BcryptCost         int
}

// GatewayConfig holds API gateway settings.
type GatewayConfig struct {
	RateLimitMax    int64
	RateLimitWindow time.Duration
	CORSOrigins     []string
}

// LogConfig holds logging settings.
type LogConfig struct {
	Level string // debug, info, warn, error
}

// LoadConfig reads configuration from environment variables with defaults.
func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:            envStr("ORA_HOST", "0.0.0.0"),
			Port:            envInt("ORA_PORT", 8080),
			ReadTimeout:     envDur("ORA_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    envDur("ORA_WRITE_TIMEOUT", 15*time.Second),
			ShutdownTimeout: envDur("ORA_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Database: DBConfig{
			Host:     envStr("ORA_DB_HOST", "localhost"),
			Port:     envInt("ORA_DB_PORT", 26257),
			User:     envStr("ORA_DB_USER", "root"),
			Password: envStr("ORA_DB_PASSWORD", ""),
			DBName:   envStr("ORA_DB_NAME", "ora"),
			SSLMode:  envStr("ORA_DB_SSLMODE", "disable"),
			MaxConns: envInt("ORA_DB_MAX_CONNS", 25),
			MinConns: envInt("ORA_DB_MIN_CONNS", 5),
		},
		Redis: RedisConfig{
			Addr:     envStr("ORA_REDIS_ADDR", "localhost:6379"),
			Password: envStr("ORA_REDIS_PASSWORD", ""),
			DB:       envInt("ORA_REDIS_DB", 0),
			PoolSize: envInt("ORA_REDIS_POOL_SIZE", 50),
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
			RefreshTokenExpiry: envDur("ORA_JWT_REFRESH_EXPIRY", 168*time.Hour),
			BcryptCost:         envInt("ORA_BCRYPT_COST", 12),
		},
		Gateway: GatewayConfig{
			RateLimitMax:    int64(envInt("ORA_RATE_LIMIT_MAX", 100)),
			RateLimitWindow: envDur("ORA_RATE_LIMIT_WINDOW", time.Minute),
			CORSOrigins:     envSlice("ORA_CORS_ORIGINS", []string{"*"}),
		},
		Log: LogConfig{
			Level: envStr("ORA_LOG_LEVEL", "info"),
		},
	}
}

// ── Environment helpers ─────────────────────────────────────────────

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
