package tools

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/config"
	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

// writeTools are the tools allowed to call a mutating PMM endpoint.
var writeTools = map[string]bool{"add_annotation": true}

// readOnlyPOST are POST routes that PMM uses for reads (gRPC-gateway style).
var readOnlyPOST = map[string]bool{
	"/v1/inventory/services:getTypes":      true,
	"/v1/management/services:discoverRDS":  true,
	"/v1/qan/metrics:getFilters":           true,
	"/v1/qan/metrics:getNames":             true,
	"/v1/qan/metrics:getReport":            true,
	"/v1/qan/query:exists":                 true,
	"/v1/qan/query:getExample":             true,
	"/v1/qan/query:getSchema":              true,
	"/v1/qan:explainFingerprint":           true,
	"/v1/qan:getHistogram":                 true,
	"/v1/qan:getLabels":                    true,
	"/v1/qan:getMetrics":                   true,
	"/v1/realtimeanalytics/queries:search": true,
	"/v1/server/updates:getStatus":         true,
}

type route struct {
	method, path string
	re           *regexp.Regexp
}

// loadRoutes reads testdata/pmm-routes-v3.11.0.txt. A {param} in a path
// matches exactly one path segment.
func loadRoutes(t *testing.T) []route {
	t.Helper()
	f, err := os.Open("testdata/pmm-routes-v3.11.0.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var routes []route
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		method, path, ok := strings.Cut(line, " ")
		if !ok {
			t.Fatalf("bad route line %q", line)
		}
		parts := regexp.MustCompile(`\{[^}]+\}`).Split(path, -1)
		for i := range parts {
			parts[i] = regexp.QuoteMeta(parts[i])
		}
		routes = append(routes, route{method, path, regexp.MustCompile("^" + strings.Join(parts, "[^/]+") + "$")})
	}
	return routes
}

type call struct{ tool, method, path string }

// TestEveryToolUsesARealPMMRoute calls each registered tool against a fake
// PMM and fails if any request uses a method+path that PMM 3.11 does not
// serve, or if a read tool calls a mutating endpoint.
func TestEveryToolUsesARealPMMRoute(t *testing.T) {
	routes := loadRoutes(t)

	var mu sync.Mutex
	var current string
	var calls []call
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, call{current, r.Method, r.URL.EscapedPath()})
		mu.Unlock()
		if r.URL.Path == "/v1/server/logs.zip" {
			var buf bytes.Buffer
			zw := zip.NewWriter(&buf)
			fw, _ := zw.Create("pmm-managed.log")
			_, _ = fw.Write([]byte("line\n"))
			_ = zw.Close()
			_, _ = w.Write(buf.Bytes())
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer fake.Close()

	client := pmm.New(&config.Config{URL: fake.URL, APIToken: "t", VerifyTLS: true, TimeoutSeconds: 5})
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	RegisterAll(server, client)

	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()

	list, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) == 0 {
		t.Fatal("no tools registered")
	}

	for _, tool := range list.Tools {
		mu.Lock()
		current = tool.Name
		mu.Unlock()
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool.Name, Arguments: sampleArgs(t, tool.InputSchema)})
		if err != nil {
			t.Errorf("%s: call failed: %v", tool.Name, err)
			continue
		}
		if res.IsError {
			t.Errorf("%s: tool returned an error: %s", tool.Name, text(res))
		}
	}

	called := map[string]bool{}
	for _, c := range calls {
		called[c.tool] = true
		if !matches(routes, c.method, c.path) {
			t.Errorf("%s: %s %s is not a PMM 3.11 route", c.tool, c.method, c.path)
		}
		mutating := c.method != http.MethodGet && !readOnlyPOST[c.path]
		if mutating && !writeTools[c.tool] {
			t.Errorf("%s: %s %s is a mutating endpoint but the tool is not an allowed write tool", c.tool, c.method, c.path)
		}
	}
	for _, tool := range list.Tools {
		if !called[tool.Name] {
			t.Errorf("%s: made no PMM request", tool.Name)
		}
	}
}

func matches(routes []route, method, path string) bool {
	for _, r := range routes {
		if r.method == method && r.re.MatchString(path) {
			return true
		}
	}
	return false
}

// sampleArgs builds arguments that satisfy a tool's input schema: every
// required property gets a placeholder value of the right type.
func sampleArgs(t *testing.T, schema any) map[string]any {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Properties map[string]struct {
			Type any `json:"type"`
		} `json:"properties"`
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	args := map[string]any{}
	for _, name := range s.Required {
		typ, _ := s.Properties[name].Type.(string)
		if arr, ok := s.Properties[name].Type.([]any); ok {
			for _, v := range arr {
				if v != "null" {
					typ, _ = v.(string)
					break
				}
			}
		}
		switch typ {
		case "array":
			args[name] = []any{"x"}
		case "integer", "number":
			args[name] = 1
		case "boolean":
			args[name] = true
		default:
			args[name] = "id-1"
		}
	}
	return args
}

func text(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, " ")
}
