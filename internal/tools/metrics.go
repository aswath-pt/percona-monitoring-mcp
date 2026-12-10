package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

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
