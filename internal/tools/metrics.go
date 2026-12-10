package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

// findByID returns a closure that searches a list response (any shape) for the
// object whose `key` field equals id. PMM 3.x removed the POST get endpoints
// for inventory, so lookups are done against the list endpoints.
func findByID(raw json.RawMessage, err error) func(id, key string) (*mcp.CallToolResult, any, error) {
	return func(id, key string) (*mcp.CallToolResult, any, error) {
		if err != nil {
			return result(nil, err)
		}
		var doc any
		if e := json.Unmarshal(raw, &doc); e != nil {
			return result(nil, e)
		}
		var found any
		var walk func(v any)
		walk = func(v any) {
			if found != nil {
				return
			}
			switch t := v.(type) {
			case map[string]any:
				if s, ok := t[key].(string); ok && s == id {
					found = t
					return
				}
				for _, c := range t {
					walk(c)
				}
			case []any:
				for _, c := range t {
					walk(c)
				}
			}
		}
		walk(doc)
		if found == nil {
			return result(nil, fmt.Errorf("%s %q not found", key, id))
		}
		b, _ := json.Marshal(found)
		return result(json.RawMessage(b), nil)
	}
}

func registerMetrics(s *mcp.Server, c *pmm.Client) {
	type queryIn struct {
		Query string `json:"query" jsonschema:"PromQL/MetricsQL expression, e.g. 'node_filesystem_avail_bytes{node_name=\"db1\",mountpoint=\"/\"}'."`
		Time  string `json:"time,omitempty" jsonschema:"Evaluation timestamp (RFC3339 or unix seconds). Default: now."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_metrics",
		Description: "Run an instant PromQL/MetricsQL query against PMM's VictoriaMetrics. Use for node_exporter data (node_filesystem_*, node_memory_*, node_cpu_*) and DB exporter metrics. Read-only. With PMM Access Control on, service-account tokens get 403; configure PMM_USERNAME/PMM_PASSWORD.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{"query": {in.Query}}
		if in.Time != "" {
			q.Set("time", in.Time)
		}
		return result(c.Get(ctx, "/prometheus/api/v1/query", q))
	})

	type rangeIn struct {
		Query string `json:"query" jsonschema:"PromQL/MetricsQL expression."`
		Start string `json:"start" jsonschema:"Start (RFC3339 or unix seconds)."`
		End   string `json:"end" jsonschema:"End (RFC3339 or unix seconds)."`
		Step  string `json:"step,omitempty" jsonschema:"Resolution step, e.g. '5m' or '1h'. Default 5m."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_metrics_range",
		Description: "Run a PromQL/MetricsQL range query against PMM's VictoriaMetrics. Use for growth/trend questions such as disk usage over 30 days. Read-only.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in rangeIn) (*mcp.CallToolResult, any, error) {
		step := in.Step
		if step == "" {
			step = "5m"
		}
		q := url.Values{"query": {in.Query}, "start": {in.Start}, "end": {in.End}, "step": {step}}
		return result(c.Get(ctx, "/prometheus/api/v1/query_range", q))
	})
}
