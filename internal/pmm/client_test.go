package pmm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/config"
)

func newTestClient(t *testing.T, srv *httptest.Server, retries int) *Client {
	t.Helper()
	cfg := &config.Config{
		URL:              srv.URL,
		APIToken:         "test-token",
		VerifyTLS:        true,
		TimeoutSeconds:   5,
		DefaultTimeRange: "1h",
		Retries:          retries,
		Transport:        "stdio",
	}
	return New(cfg)
}

func TestGetSuccessSetsHeaders(t *testing.T) {
	var gotAuth, gotUA, gotAccept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, 0)
	body, err := c.Get(context.Background(), "/v1/thing", nil)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Fatalf("body = %s", body)
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization header = %q", gotAuth)
	}
	if !strings.HasPrefix(gotUA, "pmm-mcp/") {
		t.Errorf("User-Agent header = %q", gotUA)
	}
	if gotAccept != "application/json" {
		t.Errorf("Accept header = %q", gotAccept)
	}
}

func TestGetErrorTruncatesLargeBody(t *testing.T) {
	big := strings.Repeat("A", maxErrorBodyBytes*2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(big))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, 0)
	_, err := c.Get(context.Background(), "/v1/thing", nil)
	if err == nil {
		t.Fatalf("expected error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d", apiErr.StatusCode)
	}
	if !strings.HasSuffix(apiErr.Body, "…(truncated)") {
		t.Errorf("body not truncated: len=%d suffix=%q", len(apiErr.Body), apiErr.Body[len(apiErr.Body)-20:])
	}
	if strings.Contains(err.Error(), "test-token") {
		t.Errorf("error message leaks bearer token: %s", err.Error())
	}
}

func TestPost5xxRetriesThenSucceeds(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		if n < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, 3) // 4 attempts total
	body, err := c.Post(context.Background(), "/v1/thing", map[string]any{"k": "v"})
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Fatalf("body = %s", body)
	}
	if got := atomic.LoadInt32(&hits); got != 3 {
		t.Errorf("hits = %d, want 3", got)
	}
}

func TestGatewayTimeoutNotRetried(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusGatewayTimeout)
		_, _ = w.Write([]byte(`{"code":4,"message":"Request timeout."}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, 3)
	_, err := c.Post(context.Background(), "/v1/management/services:discoverRDS", map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "Request timeout.") {
		t.Fatalf("err = %v, want PMM's 504 message", err)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("hits = %d, want 1 (504 should not retry)", got)
	}
}

func TestPost4xxNotRetried(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"nope"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, 3)
	_, err := c.Post(context.Background(), "/v1/thing", map[string]any{})
	if err == nil {
		t.Fatalf("expected error")
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("hits = %d, want 1 (4xx should not retry)", got)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("want APIError 403, got %v", err)
	}
}

func TestGetQueryStringEncoded(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, 0)
	q := url.Values{}
	q.Set("service_type", "MYSQL")
	q.Set("node_id", "/node_id/abc 123") // must be URL-encoded
	_, err := c.Get(context.Background(), "/v1/inventory/services", q)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !strings.Contains(gotQuery, "service_type=MYSQL") {
		t.Errorf("query missing service_type: %s", gotQuery)
	}
	if !strings.Contains(gotQuery, "node_id=%2Fnode_id%2Fabc+123") {
		t.Errorf("query not properly encoded: %s", gotQuery)
	}
}

func TestContextCancelStopsRetries(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, 5)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // pre-cancelled

	_, err := c.Get(ctx, "/v1/thing", nil)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !errors.Is(err, context.Canceled) {
		// New request wasn't even built, or the server returned first — either
		// way we should surface something that reads as cancellation.
		if !strings.Contains(err.Error(), "canceled") {
			t.Errorf("want cancellation error, got %v", err)
		}
	}
}

func TestDefaultPeriodShape(t *testing.T) {
	c := newTestClient(t, httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})), 0)
	from, to := c.DefaultPeriod()
	if len(from) != len("2024-01-02T15:04:05Z") || len(to) != len("2024-01-02T15:04:05Z") {
		t.Fatalf("unexpected timestamp shape: from=%s to=%s", from, to)
	}
	if from >= to {
		t.Fatalf("from %s should be < to %s", from, to)
	}
}
