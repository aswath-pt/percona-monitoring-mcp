// Package pmm is a thin read-only HTTP client for the PMM REST API.
package pmm

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/config"
)

// UserAgent is sent on every request so PMM operators can attribute traffic
// from this MCP server in their access logs.
const UserAgent = "pmm-mcp/0.1 (+https://github.com/aswath-pt/percona-monitoring-mcp)"

// maxErrorBodyBytes caps how much of an error response body is embedded in
// error messages so a runaway PMM response can't blow up the caller's context.
const maxErrorBodyBytes = 4 * 1024

// APIError is returned when the PMM API responds with a non-2xx status. The
// bearer token is never included; only the request line, status code, and a
// truncated response body are exposed.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("PMM API %s %s returned %d: %s", e.Method, e.Path, e.StatusCode, e.Body)
}

type Client struct {
	baseURL string
	token   string
	http    *http.Client
	cfg     *config.Config
}

// New builds a PMM client with a bearer token and optional TLS verification.
func New(cfg *config.Config) *Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: !cfg.VerifyTLS},
	}
	return &Client{
		baseURL: strings.TrimRight(cfg.URL, "/"),
		token:   cfg.APIToken,
		http: &http.Client{
			Timeout:   time.Duration(cfg.TimeoutSeconds) * time.Second,
			Transport: tr,
		},
		cfg: cfg,
	}
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any) (json.RawMessage, error) {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var rawBody []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal %s %s body: %w", method, path, err)
		}
		rawBody = b
	}

	// Retry policy: up to (Retries+1) attempts on transport errors and 5xx
	// responses (except 501 Not Implemented). Exponential backoff with jitter.
	attempts := c.cfg.Retries + 1
	if attempts < 1 {
		attempts = 1
	}

	var lastErr error
	for i := 0; i < attempts; i++ {
		var reader io.Reader
		if rawBody != nil {
			reader = bytes.NewReader(rawBody)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, reader)
		if err != nil {
			return nil, fmt.Errorf("build request %s %s: %w", method, path, err)
		}
		if c.cfg.Username != "" {
			req.SetBasicAuth(c.cfg.Username, c.cfg.Password)
		} else {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		req.Header.Set("User-Agent", UserAgent)
		req.Header.Set("Accept", "application/json")
		if rawBody != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.http.Do(req)
		if err != nil {
			// Do not retry after the caller's context is done.
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			lastErr = fmt.Errorf("PMM API %s %s: %w", method, path, err)
			if i < attempts-1 {
				sleepWithContext(ctx, backoff(i))
				continue
			}
			return nil, lastErr
		}

		data, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("PMM API %s %s: read body: %w", method, path, readErr)
			if i < attempts-1 && shouldRetryReadErr(readErr) {
				sleepWithContext(ctx, backoff(i))
				continue
			}
			return nil, lastErr
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return json.RawMessage(data), nil
		}

		apiErr := &APIError{
			Method:     method,
			Path:       path,
			StatusCode: resp.StatusCode,
			Body:       truncateBody(data),
		}
		if retryableStatus(resp.StatusCode) && i < attempts-1 {
			lastErr = apiErr
			sleepWithContext(ctx, backoff(i))
			continue
		}
		return nil, apiErr
	}
	return nil, lastErr
}

// retryableStatus reports whether a 5xx response is worth retrying.
// 501 means the route does not exist. 504 means PMM already waited out its
// own deadline for the operation (e.g. AWS RDS discovery gives up after 20s);
// retrying only multiplies that wait and hides PMM's error from the caller.
func retryableStatus(code int) bool {
	return code >= 500 && code != http.StatusNotImplemented && code != http.StatusGatewayTimeout
}

// Get performs a GET request, dropping empty query params.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, path, query, nil)
}

// Post performs a POST request with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, path, nil, body)
}

// DefaultPeriod returns (from, to) ISO8601 timestamps based on the configured
// default time range, mirroring the Python _default_period helper.
func (c *Client) DefaultPeriod() (string, string) {
	now := time.Now().UTC()
	hours := map[string]int{"1h": 1, "3h": 3, "6h": 6, "12h": 12, "24h": 24}
	h, ok := hours[c.cfg.DefaultTimeRange]
	if !ok {
		h = 1
	}
	start := now.Add(-time.Duration(h) * time.Hour)
	const f = "2006-01-02T15:04:05Z"
	return start.Format(f), now.Format(f)
}

func truncateBody(b []byte) string {
	if len(b) <= maxErrorBodyBytes {
		return string(b)
	}
	return string(b[:maxErrorBodyBytes]) + "…(truncated)"
}

// backoff returns the delay before attempt (i+1). Exponential with a small
// deterministic jitter derived from the attempt index — no time-of-day
// randomness so retries are reproducible in tests.
func backoff(attempt int) time.Duration {
	base := time.Duration(200*(1<<attempt)) * time.Millisecond
	if base > 4*time.Second {
		base = 4 * time.Second
	}
	// 25 * (attempt+1) ms of jitter, capped at 500ms.
	jitter := time.Duration(25*(attempt+1)) * time.Millisecond
	if jitter > 500*time.Millisecond {
		jitter = 500 * time.Millisecond
	}
	return base + jitter
}

func sleepWithContext(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

func shouldRetryReadErr(err error) bool {
	// io.ErrUnexpectedEOF and net timeouts show up here; be conservative and
	// retry all non-context errors.
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return true
}
