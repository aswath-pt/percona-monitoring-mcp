package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerAlerting(s *mcp.Server, c *pmm.Client) {
	// list_alert_rules — active alerting rules configured in PMM.
	type listAlertRulesIn struct {
		PageSize  int `json:"page_size,omitempty" jsonschema:"Number of results per page (default 50)."`
		PageIndex int `json:"page_index,omitempty" jsonschema:"Zero-based page index."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_alert_rules",
		Description: "List alerting rules configured in PMM. Each rule is based on an alert template and defines when PMM fires an alert for a specific service or node.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listAlertRulesIn) (*mcp.CallToolResult, any, error) {
		pageSize := in.PageSize
		if pageSize == 0 {
			pageSize = 50
		}
		return result(c.Post(ctx, "/v1/alerting/rules", map[string]any{
			"page_params": map[string]any{"page_size": pageSize, "index": in.PageIndex},
		}))
	})

	// list_active_alerts — alerts currently firing in PMM/Alertmanager.
	type listActiveAlertsIn struct {
		ServiceID string `json:"service_id,omitempty" jsonschema:"Filter to alerts for a specific service ID."`
		Severity  string `json:"severity,omitempty" jsonschema:"Filter by severity: SEVERITY_WARNING, SEVERITY_ERROR, SEVERITY_CRITICAL, SEVERITY_NOTICE."`
		PageSize  int    `json:"page_size,omitempty" jsonschema:"Number of results per page (default 50)."`
		PageIndex int    `json:"page_index,omitempty" jsonschema:"Zero-based page index."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_active_alerts",
		Description: "List alerts currently firing in PMM. Returns active alert instances with their severity, labels, and start time. Use this for incident triage to see what is alerting right now.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listActiveAlertsIn) (*mcp.CallToolResult, any, error) {
		pageSize := in.PageSize
		if pageSize == 0 {
			pageSize = 50
		}
		body := map[string]any{
			"page_params": map[string]any{"page_size": pageSize, "index": in.PageIndex},
		}
		if in.ServiceID != "" {
			body["service_id"] = in.ServiceID
		}
		if in.Severity != "" {
			body["severity"] = in.Severity
		}
		return result(c.Post(ctx, "/v1/alerting/alerts", body))
	})

	// list_alert_thresholds — per-target threshold overrides on alerting rules.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_alert_thresholds",
		Description: "List per-target alert threshold overrides. These are rule-parameter overrides that make a specific service or node use a different threshold than the rule's default.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/alerting/thresholds", url.Values{}))
	})

	// list_notification_channels — where alerts are routed (Slack, PagerDuty, email…).
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_notification_channels",
		Description: "List alert notification channels (Slack, PagerDuty, email, webhooks). Read-only — useful for auditing where alerts are routed.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/alerting/notification-policies", url.Values{}))
	})
}
