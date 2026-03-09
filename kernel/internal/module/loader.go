package module

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Loader starts/stops module processes and performs health checks.
type Loader struct {
	logger     *slog.Logger
	httpClient *http.Client
}

// NewLoader creates a module Loader.
func NewLoader(logger *slog.Logger) *Loader {
	return &Loader{
		logger: logger,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// StartModule starts a module process or container.
// In a Kubernetes deployment, this would create/update a Deployment.
// In Docker Compose, it would run `docker compose up -d <service>`.
// This skeleton implementation expects the module to already be running
// and simply performs a health check.
func (l *Loader) StartModule(ctx context.Context, inst *Instance, manifest *Manifest) error {
	l.logger.Info("starting module",
		"module", inst.Name,
		"version", inst.Version,
		"endpoint", inst.Endpoint,
	)

	// In production: spawn container via Docker/K8s API.
	// For the skeleton, we assume modules run as sidecars or separate deployments.

	// Wait for health check.
	healthURL := inst.Endpoint + manifest.HealthCheck
	if manifest.HealthCheck == "" {
		healthURL = inst.Endpoint + "/healthz"
	}

	if err := l.waitForHealth(ctx, healthURL, 30*time.Second); err != nil {
		return fmt.Errorf("module %s health check failed: %w", inst.Name, err)
	}

	l.logger.Info("module started successfully", "module", inst.Name)
	return nil
}

// StopModule stops a module process or container.
func (l *Loader) StopModule(ctx context.Context, inst *Instance) error {
	l.logger.Info("stopping module",
		"module", inst.Name,
		"endpoint", inst.Endpoint,
	)

	// In production: delete/scale-down container via Docker/K8s API.
	// For the skeleton, this is a no-op notification.

	l.logger.Info("module stopped", "module", inst.Name)
	return nil
}

// CheckHealth performs a single health check against a module.
func (l *Loader) CheckHealth(ctx context.Context, endpoint string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}

	resp, err := l.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unhealthy: status %d", resp.StatusCode)
	}
	return nil
}

// waitForHealth polls the health endpoint with exponential backoff.
func (l *Loader) waitForHealth(ctx context.Context, url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	backoff := 500 * time.Millisecond
	maxBackoff := 5 * time.Second

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for %s", url)
		}

		err := l.CheckHealth(ctx, url)
		if err == nil {
			return nil
		}

		l.logger.Debug("health check pending", "url", url, "error", err, "retry_in", backoff)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}

		backoff = backoff * 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}
