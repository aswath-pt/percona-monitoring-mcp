package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerServer(s *mcp.Server, c *pmm.Client) {
	// get_server_version
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_version",
		Description: "Get the PMM server version, distribution, and timestamp.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/version", url.Values{}))
	})

	// check_for_updates
	mcp.AddTool(s, &mcp.Tool{
		Name:        "check_for_updates",
		Description: "Check whether a PMM server update is available, and if so, what version.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/updates", url.Values{}))
	})

	// get_server_settings
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_settings",
		Description: "Get current PMM server configuration: data retention, telemetry, STT, etc.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/settings", url.Values{}))
	})

	// get_server_readiness
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_readiness",
		Description: "Check whether the PMM server is ready to serve requests (liveness probe).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/readyz", url.Values{}))
	})

	// get_ha_status
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_ha_status",
		Description: "Get the High Availability status: which node is the leader, cluster members.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/ha/status", url.Values{}))
	})

	// list_changelogs
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_changelogs",
		Description: "List PMM server changelogs / release notes available on this instance.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/updates/changelogs", url.Values{}))
	})

	// list_alert_templates
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_alert_templates",
		Description: "List all alerting rule templates defined in PMM. Templates define the alert expressions, severity, and label schema that alert rules are based on. PMM 3.11+ ships a built-in 'qan_alerts' template that fires when the slowest query on a MySQL, PostgreSQL or MongoDB service runs longer than 10 seconds.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/alerting/templates", url.Values{}))
	})

	// list_users
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_users",
		Description: "List all PMM user accounts.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/users", url.Values{}))
	})

	// get_current_user
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_current_user",
		Description: "Get the details of the currently authenticated user.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/users/me", url.Values{}))
	})

	// get_readonly_settings — a subset of settings safe to expose to Viewer-only tokens.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_readonly_settings",
		Description: "Get the read-only, non-sensitive subset of PMM server settings. Works with tokens that lack permission for the full settings endpoint.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/settings/readonly", url.Values{}))
	})

	// get_server_logs — PMM server logs. PMM serves them only as a zip archive,
	// so unpack it here and return text, never raw zip bytes.
	type getServerLogsIn struct {
		File  string `json:"file,omitempty" jsonschema:"Log file to return, e.g. 'pmm-managed.log' or 'grafana.log'. Omit to list the files in the archive."`
		Lines int    `json:"lines,omitempty" jsonschema:"Number of most recent lines per file (default 200, max 5000)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_logs",
		Description: "Read PMM server logs (pmm-managed, Grafana, VictoriaMetrics, ClickHouse, nginx, ...). Call without 'file' to list available log files, then with 'file' to read its last lines. Logs can contain internal hostnames and operational detail.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getServerLogsIn) (*mcp.CallToolResult, any, error) {
		lines := in.Lines
		if lines <= 0 {
			lines = 200
		}
		if lines > 5000 {
			lines = 5000
		}
		raw, err := c.Get(ctx, "/v1/server/logs.zip", url.Values{"line-count": {intToStr(lines)}})
		if err != nil {
			return nil, nil, err
		}
		text, err := readLogsZip(raw, in.File)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})

	// get_update_status — progress of an in-flight PMM server update.
	// The auth_token and log_offset request fields are deprecated in 3.11.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_update_status",
		Description: "Get the progress and log output of an in-flight PMM server update. Poll this after an operator has started an update that check_for_updates reported.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/server/updates:getStatus", map[string]any{}))
	})

	// check_leadership — HA leader check
	mcp.AddTool(s, &mcp.Tool{
		Name:        "check_leadership",
		Description: "Return whether this PMM node is the current HA cluster leader. Useful for scripts that should only run on the leader.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/leaderHealthCheck", url.Values{}))
	})

	// list_ha_nodes
	// PMM 3.11.0: the response now includes nodes with status "dead" (failed)
	// and "left" (clean shutdown / restarting) in addition to "alive" nodes.
	// Count only status=="alive" nodes to assess cluster health; "dead" nodes
	// need attention.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_ha_nodes",
		Description: "List all nodes in the PMM HA cluster with their role and status. PMM 3.11+: response includes nodes with status 'dead' (failed) and 'left' (restarting) in addition to 'alive'. To count healthy members, filter by status=='alive'; a 'dead' node needs attention.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/ha/nodes", url.Values{}))
	})
}
