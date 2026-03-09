package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// ConfigAccessor provides access to module configuration.
// Config values are resolved hierarchically: module → tenant → global.
type ConfigAccessor struct {
	kernelURL  string
	token      string
	module     string
	httpClient *http.Client
	cache      map[string]string // locally cached values
}

// newConfigAccessor creates a ConfigAccessor.
func newConfigAccessor(kernelURL, token, module string) *ConfigAccessor {
	if kernelURL == "" {
		kernelURL = "http://localhost:8080"
	}
	return &ConfigAccessor{
		kernelURL:  kernelURL,
		token:      token,
		module:     module,
		httpClient: &http.Client{Timeout: 5 * time.Second},
		cache:      make(map[string]string),
	}
}

// Get retrieves a single config value by key, resolved with module scope.
func (c *ConfigAccessor) Get(ctx context.Context, key string) (string, error) {
	// Check local cache first
	if v, ok := c.cache[key]; ok {
		return v, nil
	}

	all, err := c.GetAll(ctx)
	if err != nil {
		return "", err
	}
	return all[key], nil
}

// GetAll retrieves all resolved config values for this module.
func (c *ConfigAccessor) GetAll(ctx context.Context) (map[string]string, error) {
	url := fmt.Sprintf("%s/api/v1/config/resolve?module=%s", c.kernelURL, c.module)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("config request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("config error %d: %s", resp.StatusCode, string(body))
	}

	var cfg map[string]string
	if err := json.Unmarshal(body, &cfg); err != nil {
		return nil, err
	}

	// Update local cache
	for k, v := range cfg {
		c.cache[k] = v
	}

	return cfg, nil
}

// GetWithDefault returns the config value or a default if not set.
func (c *ConfigAccessor) GetWithDefault(ctx context.Context, key, defaultValue string) string {
	v, err := c.Get(ctx, key)
	if err != nil || v == "" {
		return defaultValue
	}
	return v
}

// GetEnv returns an environment variable with a fallback.
// Useful for module-specific env config that doesn't go through the kernel.
func GetEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
