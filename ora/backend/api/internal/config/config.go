package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
}

func Load() Config {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}
	dbURL := os.Getenv("COCKROACH_URL")
	if dbURL == "" {
		dbURL = "postgresql://root@localhost:26257/ora?sslmode=disable"
	}
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}
	return Config{Port: port, DatabaseURL: dbURL, RedisURL: redisURL}
}
