package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerQAN(s *mcp.Server, c *pmm.Client) {
	// get_query_report
	type getQueryReportIn struct {
		ServiceName     string   `json:"service_name,omitempty" jsonschema:"Filter to a specific service name."`
		PeriodStartFrom string   `json:"period_start_from,omitempty" jsonschema:"ISO8601 start time (e.g. 2024-01-15T10:00:00Z). Defaults to configured range."`
		PeriodStartTo   string   `json:"period_start_to,omitempty" jsonschema:"ISO8601 end time. Defaults to now."`
		GroupBy         string   `json:"group_by,omitempty" jsonschema:"Dimension to group by — 'queryid' (default) or 'service_name'."`
		OrderBy         string   `json:"order_by,omitempty" jsonschema:"Sort field. Prefix with '-' for descending. Common: '-load', '-count', '-query_time'. Default '-load'."`
		Limit           int      `json:"limit,omitempty" jsonschema:"Number of rows to return (default 20, max 100)."`
		Offset          int      `json:"offset,omitempty" jsonschema:"Pagination offset."`
		Search          string   `json:"search,omitempty" jsonschema:"Text search filter on query fingerprint."`
		Columns         []string `json:"columns,omitempty" jsonschema:"Specific metric columns to include (e.g. ['query_time', 'lock_time', 'rows_sent'])."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_query_report",
		Description: "Get a ranked report of queries sorted by load/latency. This is the primary tool for finding slow or expensive queries.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQueryReportIn) (*mcp.CallToolResult, any, error) {
		from, to := c.DefaultPeriod()
		if in.PeriodStartFrom != "" {
			from = in.PeriodStartFrom
		}
		if in.PeriodStartTo != "" {
			to = in.PeriodStartTo
		}
		groupBy := in.GroupBy
		if groupBy == "" {
			groupBy = "queryid"
		}
		orderBy := in.OrderBy
		if orderBy == "" {
			orderBy = "-load"
		}
		limit := in.Limit
		if limit == 0 {
			limit = 20
		}
		body := map[string]any{
			"period_start_from": from,
			"period_start_to":   to,
			"group_by":          groupBy,
			"order_by":          orderBy,
			"limit":             limit,
			"offset":            in.Offset,
		}
		if in.ServiceName != "" {
			body["labels"] = []map[string]any{{"key": "service_name", "value": []string{in.ServiceName}}}
		}
		if in.Search != "" {
			body["search"] = in.Search
		}
		if len(in.Columns) > 0 {
			body["columns"] = in.Columns
		}
		return result(c.Post(ctx, "/v1/qan/metrics:getReport", body))
	})

	// get_query_metrics
	type getQueryMetricsIn struct {
		FilterBy          string   `json:"filter_by" jsonschema:"The query fingerprint ID or service name to fetch metrics for."`
		PeriodStartFrom   string   `json:"period_start_from,omitempty" jsonschema:"ISO8601 start time."`
		PeriodStartTo     string   `json:"period_start_to,omitempty" jsonschema:"ISO8601 end time."`
		GroupBy           string   `json:"group_by,omitempty" jsonschema:"Dimension for filter_by — 'queryid' or 'service_name'."`
		ServiceName       string   `json:"service_name,omitempty" jsonschema:"Optionally scope to a specific service."`
		IncludeOnlyFields []string `json:"include_only_fields,omitempty" jsonschema:"List of metric field names to include (reduces response size)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_query_metrics",
		Description: "Get detailed metrics (p99, avg, rate, sparkline) for a specific query or service.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQueryMetricsIn) (*mcp.CallToolResult, any, error) {
		from, to := c.DefaultPeriod()
		if in.PeriodStartFrom != "" {
			from = in.PeriodStartFrom
		}
		if in.PeriodStartTo != "" {
			to = in.PeriodStartTo
		}
		groupBy := in.GroupBy
		if groupBy == "" {
			groupBy = "queryid"
		}
		body := map[string]any{
			"filter_by":         in.FilterBy,
			"group_by":          groupBy,
			"period_start_from": from,
			"period_start_to":   to,
		}
		if in.ServiceName != "" {
			body["labels"] = []map[string]any{{"key": "service_name", "value": []string{in.ServiceName}}}
		}
		if len(in.IncludeOnlyFields) > 0 {
			body["include_only_fields"] = in.IncludeOnlyFields
		}
		return result(c.Post(ctx, "/v1/qan:getMetrics", body))
	})

	// get_query_example
	type getQueryExampleIn struct {
		FilterBy        string `json:"filter_by" jsonschema:"The query ID / fingerprint to retrieve examples for."`
		PeriodStartFrom string `json:"period_start_from,omitempty" jsonschema:"ISO8601 start time."`
		PeriodStartTo   string `json:"period_start_to,omitempty" jsonschema:"ISO8601 end time."`
		Limit           int    `json:"limit,omitempty" jsonschema:"Maximum number of examples to return (default 5)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_query_example",
		Description: "Get real example query texts (with actual parameter values) for a query fingerprint.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQueryExampleIn) (*mcp.CallToolResult, any, error) {
		from, to := c.DefaultPeriod()
		if in.PeriodStartFrom != "" {
			from = in.PeriodStartFrom
		}
		if in.PeriodStartTo != "" {
			to = in.PeriodStartTo
		}
		limit := in.Limit
		if limit == 0 {
			limit = 5
		}
		return result(c.Post(ctx, "/v1/qan/query:getExample", map[string]any{
			"filter_by":         in.FilterBy,
			"period_start_from": from,
			"period_start_to":   to,
			"limit":             limit,
		}))
	})

	// get_qan_labels
	type getQANLabelsIn struct {
		PeriodStartFrom string `json:"period_start_from,omitempty" jsonschema:"ISO8601 start time."`
		PeriodStartTo   string `json:"period_start_to,omitempty" jsonschema:"ISO8601 end time."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_qan_labels",
		Description: "List all available QAN dimension labels and their values for the time period. Useful for discovering what services, environments, and clusters have query data.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQANLabelsIn) (*mcp.CallToolResult, any, error) {
		from, to := c.DefaultPeriod()
		if in.PeriodStartFrom != "" {
			from = in.PeriodStartFrom
		}
		if in.PeriodStartTo != "" {
			to = in.PeriodStartTo
		}
		return result(c.Post(ctx, "/v1/qan:getLabels", map[string]any{
			"period_start_from": from,
			"period_start_to":   to,
		}))
	})

	// get_query_plan
	type getQueryPlanIn struct {
		QueryID   string `json:"queryid" jsonschema:"The query fingerprint ID whose stored execution plan should be returned."`
		ServiceID string `json:"service_id,omitempty" jsonschema:"Service ID to take the plan from. Recommended when the same query runs on several services."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_query_plan",
		Description: "Get the stored execution plan (planid + plan text) for a query fingerprint. Returns {} when PMM has no plan or does not know the queryid. Only the PostgreSQL pg_stat_monitor QAN agent sends plans, and only with pg_stat_monitor.pgsm_enable_query_plan = on; pg_stat_statements never does. Pass service_id: without it PMM picks any one row for the queryid, which may have no plan.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQueryPlanIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.ServiceID != "" {
			q.Set("service_id", in.ServiceID)
		}
		return result(c.Get(ctx, "/v1/qan/query/"+seg(in.QueryID)+"/plan", q))
	})

	// get_query_schema
	type getQuerySchemaIn struct {
		ServiceID string `json:"service_id" jsonschema:"The monitored service ID."`
		QueryID   string `json:"query_id" jsonschema:"The query fingerprint ID."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_query_schema",
		Description: "Get the schema name QAN recorded for a query on a given service. PostgreSQL QAN agents record only the database, never a schema, so this returns {} for PostgreSQL services; use get_query_metrics or get_qan_labels for the database name.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQuerySchemaIn) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/qan/query:getSchema", map[string]any{
			"service_id": in.ServiceID,
			"query_id":   in.QueryID,
		}))
	})

	// get_explain_fingerprint
	type getExplainFingerprintIn struct {
		ServiceID string `json:"serviceid" jsonschema:"The monitored service ID."`
		QueryID   string `json:"query_id" jsonschema:"The query fingerprint ID."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_explain_fingerprint",
		Description: "Get the EXPLAIN-fingerprint form of a query — a placeholder-safe version PMM uses to run EXPLAIN against a service.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getExplainFingerprintIn) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/qan:explainFingerprint", map[string]any{
			"serviceid": in.ServiceID,
			"query_id":  in.QueryID,
		}))
	})

	// get_query_histogram
	type getQueryHistogramIn struct {
		QueryID         string `json:"queryid,omitempty" jsonschema:"Query fingerprint ID to build the histogram for."`
		ServiceName     string `json:"service_name,omitempty" jsonschema:"Optionally scope to a service name."`
		PeriodStartFrom string `json:"period_start_from,omitempty" jsonschema:"ISO8601 start time."`
		PeriodStartTo   string `json:"period_start_to,omitempty" jsonschema:"ISO8601 end time."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_query_histogram",
		Description: "Get a query-time histogram for a query fingerprint. Reveals latency distribution and multi-modal behavior a p99 hides.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQueryHistogramIn) (*mcp.CallToolResult, any, error) {
		from, to := c.DefaultPeriod()
		if in.PeriodStartFrom != "" {
			from = in.PeriodStartFrom
		}
		if in.PeriodStartTo != "" {
			to = in.PeriodStartTo
		}
		body := map[string]any{
			"period_start_from": from,
			"period_start_to":   to,
		}
		if in.QueryID != "" {
			body["queryid"] = in.QueryID
		}
		if in.ServiceName != "" {
			body["labels"] = []map[string]any{{"key": "service_name", "value": []string{in.ServiceName}}}
		}
		return result(c.Post(ctx, "/v1/qan:getHistogram", body))
	})

	// list_qan_metric_names
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_qan_metric_names",
		Description: "List all QAN metric column names available on this PMM instance. Useful before choosing a column list for get_query_report. Returns 403 if PMM access control is on and a service-account token is used; use PMM_USERNAME/PMM_PASSWORD (a user account) for QAN.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/qan/metrics:getNames", map[string]any{}))
	})

	// get_qan_filters
	type getQANFiltersIn struct {
		PeriodStartFrom string `json:"period_start_from,omitempty" jsonschema:"ISO8601 start time."`
		PeriodStartTo   string `json:"period_start_to,omitempty" jsonschema:"ISO8601 end time."`
		MainMetricName  string `json:"main_metric_name,omitempty" jsonschema:"Main metric to rank filters by (e.g. 'query_time')."`
		ServiceName     string `json:"service_name,omitempty" jsonschema:"Optionally scope to a service name."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_qan_filters",
		Description: "Get filterable QAN dimensions and their values, ranked by a metric. Helpful for narrowing down which cluster/service/user contributes most load.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getQANFiltersIn) (*mcp.CallToolResult, any, error) {
		from, to := c.DefaultPeriod()
		if in.PeriodStartFrom != "" {
			from = in.PeriodStartFrom
		}
		if in.PeriodStartTo != "" {
			to = in.PeriodStartTo
		}
		body := map[string]any{
			"period_start_from": from,
			"period_start_to":   to,
		}
		if in.MainMetricName != "" {
			body["main_metric_name"] = in.MainMetricName
		}
		if in.ServiceName != "" {
			body["labels"] = []map[string]any{{"key": "service_name", "value": []string{in.ServiceName}}}
		}
		return result(c.Post(ctx, "/v1/qan/metrics:getFilters", body))
	})

	// check_query_exists
	type checkQueryExistsIn struct {
		ServiceID string `json:"serviceid" jsonschema:"The monitored service ID."`
		Query     string `json:"query" jsonschema:"The query fingerprint (or full text) to check for in ClickHouse."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "check_query_exists",
		Description: "Check whether QAN has ingested a given query fingerprint for a service. Useful to confirm the agent is reporting data before deeper analysis.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in checkQueryExistsIn) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/qan/query:exists", map[string]any{
			"serviceid": in.ServiceID,
			"query":     in.Query,
		}))
	})

	// qan_healthcheck — QAN API readiness.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "qan_healthcheck",
		Description: "Check whether the QAN API (ClickHouse backend) is ready. Call this before running heavy QAN queries to confirm the backend is up.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/qan/health", nil))
	})
}
