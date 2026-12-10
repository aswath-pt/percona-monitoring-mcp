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

	// list_active_alerts — alerts currently firing via PMM's Alertmanager proxy.
	// PMM proxies Alertmanager at /alertmanager/api/v2/alerts (GET).
	type listActiveAlertsIn struct {
		Filter    []string `json:"filter,omitempty" jsonschema:"Optional Alertmanager label matchers, e.g. ['severity=critical', 'service_name=mysql-prod']. Each entry is a label=value pair."`
		Silenced  bool     `json:"silenced,omitempty" jsonschema:"If true, include silenced alerts (default false — only active/unsilenced)."`
		Inhibited bool     `json:"inhibited,omitempty" jsonschema:"If true, include inhibited alerts (default false)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_active_alerts",
		Description: "List alerts currently firing in PMM's Alertmanager. Returns active alert instances with their labels, annotations, severity, and start time. Use for incident triage to see what is alerting right now.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listActiveAlertsIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		for _, f := range in.Filter {
			q.Add("filter", f)
		}
		if in.Silenced {
			q.Set("silenced", "true")
		}
		if in.Inhibited {
			q.Set("inhibited", "true")
		}
		return result(c.Get(ctx, "/alertmanager/api/v2/alerts", q))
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
