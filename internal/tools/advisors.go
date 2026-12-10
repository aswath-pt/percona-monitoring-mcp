package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerAdvisors(s *mcp.Server, c *pmm.Client) {
	// list_advisor_checks
	// PMM 3.11.0: replaces the removed GET /v1/advisors endpoint.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_advisor_checks",
		Description: "List all individual advisor checks with their names, summaries, and enabled status. (PMM 3.11+: also replaces the old list_advisors endpoint.)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/advisors/checks", url.Values{}))
	})

	// list_advisor_insights
	// PMM 3.11.0: replaces both GET /v1/advisors/failedServices and
	// POST /v1/advisors/checks/failed. Returns the history of check results
	// (insights) including outcomes, service names, and severities.
	type listAdvisorInsightsIn struct {
		ServiceName string `json:"service_name,omitempty" jsonschema:"Filter insights to a specific service name."`
		CheckName   string `json:"check_name,omitempty" jsonschema:"Filter insights to a specific advisor check name."`
		Severity    string `json:"severity,omitempty" jsonschema:"Filter by severity: NOTICE, WARNING, ERROR, CRITICAL (or SEVERITY_WARNING etc.)."`
		PageSize    int    `json:"page_size,omitempty" jsonschema:"Number of results per page (default 50)."`
		PageIndex   int    `json:"page_index,omitempty" jsonschema:"Zero-based page index for pagination."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_advisor_insights",
		Description: "List advisor check insights (results), including outcomes, service names, and severities. PMM 3.11 removed the endpoints behind list_advisors, list_failed_services and get_failed_checks; use this tool and list_advisor_checks instead.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listAdvisorInsightsIn) (*mcp.CallToolResult, any, error) {
		pageSize := in.PageSize
		if pageSize == 0 {
			pageSize = 50
		}
		q := url.Values{
			"page_size":  {intToStr(pageSize)},
			"page_index": {intToStr(in.PageIndex)},
		}
		if in.ServiceName != "" {
			q.Set("service_name", in.ServiceName)
		}
		if in.CheckName != "" {
			q.Set("check_name", in.CheckName)
		}
		if in.Severity != "" {
			q.Set("severity", enumName("SEVERITY_", "", in.Severity))
		}
		return result(c.Get(ctx, "/v1/advisors/insights", q))
	})

	// list_advisor_runs
	// Returns the chronological history of advisor check executions with totals.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_advisor_runs",
		Description: "List the history of advisor check executions (runs) with their totals and timestamps. Use to verify how recently checks ran and whether the results are fresh.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/advisors/runs", url.Values{}))
	})

	// list_advisor_schedules
	// PMM 3.11.0: replaces the removed advisor_run_intervals setting.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_advisor_schedules",
		Description: "List advisor check schedules — when checks run automatically, their next and most recent run times. PMM 3.11+: replaces the old advisor_run_intervals server setting.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/advisors/schedules", url.Values{}))
	})

	// get_advisor_check
	// Returns a single check by name, including its queries and script.
	type getAdvisorCheckIn struct {
		CheckName string `json:"check_name" jsonschema:"The advisor check name (e.g. 'mysql_version')."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_advisor_check",
		Description: "Get a single advisor check by name, including its queries and script. Useful to understand exactly what a failing check tests.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getAdvisorCheckIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/advisors/checks/"+seg(in.CheckName), url.Values{}))
	})
}
