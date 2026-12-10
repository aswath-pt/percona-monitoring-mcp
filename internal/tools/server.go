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
		return result(c.Get(ctx, "/v1/version", url.Values{}))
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
		return result(c.Post(ctx, "/v1/server/settings:get", map[string]any{}))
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
		return result(c.Get(ctx, "/v1/server/changelogs", url.Values{}))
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

	// get_server_logs — download PMM server logs (pmm-managed, Grafana, etc.).
	type getServerLogsIn struct {
		PprofEnabled bool `json:"pprof_enabled,omitempty" jsonschema:"Set true to include pprof profiling data in the log archive. Increases response size significantly."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_logs",
		Description: "Download PMM server logs (pmm-managed, Grafana, VictoriaMetrics, ClickHouse, etc.) as a zip archive returned as base64. Use for diagnosing PMM server issues. Omit pprof_enabled unless you need profiling data.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getServerLogsIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.PprofEnabled {
			q.Set("pprof_enabled", "true")
		}
		return result(c.Get(ctx, "/v1/server/logs.zip", q))
	})

	// get_update_status — check the progress of an in-flight PMM update.
	type getUpdateStatusIn struct {
		AuthToken string `json:"auth_token,omitempty" jsonschema:"Auth token returned by the update start call. Required to track a specific update."`
		LogOffset uint32 `json:"log_offset,omitempty" jsonschema:"Byte offset for paginated log streaming during an update."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_update_status",
		Description: "Get the progress and log output of an in-flight PMM server update. Poll this after check_for_updates shows an update is available and an operator has started it.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getUpdateStatusIn) (*mcp.CallToolResult, any, error) {
		body := map[string]any{}
		if in.AuthToken != "" {
			body["auth_token"] = in.AuthToken
		}
		if in.LogOffset > 0 {
			body["log_offset"] = in.LogOffset
		}
		return result(c.Post(ctx, "/v1/server/updates/status", body))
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
