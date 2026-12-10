package tools

import (
	"context"
	"net/url"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerAlerting(s *mcp.Server, c *pmm.Client) {
	// PMM 3 alerting is Grafana-managed alerting. PMM's own API has no
	// read endpoint for rules or firing alerts (POST /v1/alerting/rules is
	// CreateRule, a write), so the read tools below use Grafana's API, which
	// PMM serves under /graph.

	// list_alert_rules — alert rules with their current state.
	type listAlertRulesIn struct {
		State    string `json:"state,omitempty" jsonschema:"Only rules in this state: firing, pending, inactive, nodata or error."`
		RuleName string `json:"rule_name,omitempty" jsonschema:"Only the rule with this exact name."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_alert_rules",
		Description: "List the alert rules configured in PMM (Grafana-managed alerting), grouped by folder and rule group, with each rule's current state, health, query and labels.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listAlertRulesIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.State != "" {
			q.Set("state", in.State)
		}
		if in.RuleName != "" {
			q.Set("rule_name", in.RuleName)
		}
		return result(c.Get(ctx, "/graph/api/prometheus/grafana/api/v1/rules", q))
	})

	// list_active_alerts — alert instances currently firing.
	type listActiveAlertsIn struct {
		Filter    []string `json:"filter,omitempty" jsonschema:"Optional label matchers, e.g. ['severity=\"critical\"', 'service_name=\"mysql-prod\"']."`
		Silenced  bool     `json:"silenced,omitempty" jsonschema:"If true, also include silenced alerts."`
		Inhibited bool     `json:"inhibited,omitempty" jsonschema:"If true, also include inhibited alerts."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_active_alerts",
		Description: "List alerts currently firing in PMM, with their labels, annotations, severity and start time. Use for incident triage to see what is alerting right now.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listActiveAlertsIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{
			"active":    {"true"},
			"silenced":  {strconv.FormatBool(in.Silenced)},
			"inhibited": {strconv.FormatBool(in.Inhibited)},
		}
		for _, f := range in.Filter {
			q.Add("filter", f)
		}
		return result(c.Get(ctx, "/graph/api/alertmanager/grafana/api/v2/alerts", q))
	})

	// list_alert_thresholds — per-target threshold overrides on alerting rules.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_alert_thresholds",
		Description: "List per-target alert threshold overrides. These are rule-parameter overrides that make a specific service or node use a different threshold than the rule's default.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/alerting/thresholds", url.Values{}))
	})

	// list_notification_channels — the alert routing (notification policy) tree.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_notification_channels",
		Description: "Show how PMM routes alerts: the notification policy tree with each route's contact point name, label matchers and grouping. Needs a token or user with Grafana alerting provisioning read access (Admin by default).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/graph/api/v1/provisioning/policies", nil))
	})
}
