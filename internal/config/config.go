// Package config loads PMM MCP server settings from environment variables.
// Mirrors the Python pydantic Settings (env prefix PMM_).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// AllowedTimeRanges lists the QAN lookback values PMM_DEFAULT_TIME_RANGE
// accepts, matching the Python implementation.
var AllowedTimeRanges = []string{"1h", "3h", "6h", "12h", "24h"}

// AllowedTransports lists valid PMM_TRANSPORT values.
var AllowedTransports = []string{"stdio", "http"}

type Config struct {
	// PMM connection
	URL      string
	APIToken string
	// Optional user-account credentials (HTTP Basic). Take precedence over
	// APIToken. Required for QAN and /prometheus when PMM Access Control is on.
	Username         string
	Password         string
	VerifyTLS        bool
	TimeoutSeconds   int
	DefaultTimeRange string
	Retries          int // number of retries on transient failures (5xx / transport)

	// MCP server transport
	Transport string // "stdio" | "http"
	Host      string
	Port      int

	// Client-facing auth token (required when Transport == "http").
	// Clients must send: Authorization: Bearer <MCPAuthToken>
	MCPAuthToken string
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// Load reads configuration from the environment. Unset or blank values fall
// back to the documented defaults.
func Load() *Config {
	return &Config{
		URL:              env("PMM_URL", ""),
		APIToken:         env("PMM_API_TOKEN", ""),
		Username:         env("PMM_USERNAME", ""),
		Password:         env("PMM_PASSWORD", ""),
		VerifyTLS:        envBool("PMM_VERIFY_TLS", true),
		TimeoutSeconds:   envInt("PMM_TIMEOUT_SECONDS", 30),
		DefaultTimeRange: env("PMM_DEFAULT_TIME_RANGE", "1h"),
		Retries:          envInt("PMM_RETRIES", 2),
		Transport:        env("PMM_TRANSPORT", "stdio"),
		Host:             env("PMM_HOST", "127.0.0.1"),
		Port:             envInt("PMM_PORT", 9000),
		MCPAuthToken:     env("PMM_MCP_AUTH_TOKEN", ""),
	}
}

// Validate returns a non-nil error if the configuration is unusable. It never
// touches the network — only value shape checks.
func (c *Config) Validate() error {
	if c.URL == "" {
		return fmt.Errorf("PMM_URL is required")
	}
	if (c.Username == "") != (c.Password == "") {
		return fmt.Errorf("PMM_USERNAME and PMM_PASSWORD must be set together")
	}
	if c.APIToken == "" && c.Username == "" {
		return fmt.Errorf("PMM_API_TOKEN (or PMM_USERNAME and PMM_PASSWORD) is required")
	}
	if !strings.HasPrefix(c.URL, "http://") && !strings.HasPrefix(c.URL, "https://") {
		return fmt.Errorf("PMM_URL must start with http:// or https:// (got %q)", c.URL)
	}
	if c.TimeoutSeconds <= 0 {
		return fmt.Errorf("PMM_TIMEOUT_SECONDS must be > 0 (got %d)", c.TimeoutSeconds)
	}
	if c.Retries < 0 {
		return fmt.Errorf("PMM_RETRIES must be >= 0 (got %d)", c.Retries)
	}
	if !contains(AllowedTimeRanges, c.DefaultTimeRange) {
		return fmt.Errorf("PMM_DEFAULT_TIME_RANGE must be one of %v (got %q)", AllowedTimeRanges, c.DefaultTimeRange)
	}
	if !contains(AllowedTransports, c.Transport) {
		return fmt.Errorf("PMM_TRANSPORT must be one of %v (got %q)", AllowedTransports, c.Transport)
	}
	if c.Transport == "http" {
		if c.MCPAuthToken == "" {
			return fmt.Errorf("PMM_MCP_AUTH_TOKEN is required when PMM_TRANSPORT=http")
		}
		if c.Port <= 0 || c.Port > 65535 {
			return fmt.Errorf("PMM_PORT must be between 1 and 65535 (got %d)", c.Port)
		}
	}
	return nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
