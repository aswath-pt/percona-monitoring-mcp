package config

import "testing"

func TestValidate(t *testing.T) {
	base := func() *Config {
		return &Config{
			URL:              "https://pmm.example",
			APIToken:         "glsa_test",
			VerifyTLS:        true,
			TimeoutSeconds:   30,
			DefaultTimeRange: "1h",
			Retries:          2,
			Transport:        "stdio",
			Host:             "0.0.0.0",
			Port:             9000,
		}
	}

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{"defaults ok", func(*Config) {}, false},
		{"missing url", func(c *Config) { c.URL = "" }, true},
		{"missing token", func(c *Config) { c.APIToken = "" }, true},
		{"url without scheme", func(c *Config) { c.URL = "pmm.example" }, true},
		{"bad timeout", func(c *Config) { c.TimeoutSeconds = 0 }, true},
		{"negative retries", func(c *Config) { c.Retries = -1 }, true},
		{"bad time range", func(c *Config) { c.DefaultTimeRange = "2h" }, true},
		{"bad transport", func(c *Config) { c.Transport = "ws" }, true},
		{"http needs auth token", func(c *Config) {
			c.Transport = "http"
			c.MCPAuthToken = ""
		}, true},
		{"http with auth token ok", func(c *Config) {
			c.Transport = "http"
			c.MCPAuthToken = "s3cret"
		}, false},
		{"http bad port", func(c *Config) {
			c.Transport = "http"
			c.MCPAuthToken = "s3cret"
			c.Port = 0
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := base()
			tt.mutate(c)
			err := c.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() err = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
