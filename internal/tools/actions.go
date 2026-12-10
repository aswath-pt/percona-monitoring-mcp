package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerActions(s *mcp.Server, c *pmm.Client) {
	// get_action — read the result of an already-started action (read-only).
	//
	// Only the GET endpoint is exposed; starting or cancelling actions would
	// break the read-only contract of this server.
	type getActionIn struct {
		ActionID string `json:"action_id" jsonschema:"The action ID returned by a previously started PMM action."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_action",
		Description: "Get the result of a previously started PMM action (e.g. a Percona Toolkit summary run). Read-only — this tool cannot start or cancel actions.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getActionIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/actions/"+seg(in.ActionID), url.Values{}))
	})
}
