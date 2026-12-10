package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerManagement(s *mcp.Server, c *pmm.Client) {
	// add_annotation — posts a timeline annotation to PMM/Grafana.
	// This is the one intentional lightweight write: annotations mark events
	// (deployments, config changes, restarts) on monitoring dashboards and
	// do not mutate any database or agent state.
	type addAnnotationIn struct {
		Text         string   `json:"text" jsonschema:"Annotation text, e.g. 'Deployed v2.4.1' or 'Increased connection pool'."`
		Tags         []string `json:"tags,omitempty" jsonschema:"Optional tags to attach, e.g. ['deploy', 'mysql', 'prod']."`
		ServiceNames []string `json:"service_names,omitempty" jsonschema:"Scope the annotation to these monitored service names."`
		NodeName     string   `json:"node_name,omitempty" jsonschema:"Scope the annotation to a specific monitored node name."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "add_annotation",
		Description: "Add a timeline annotation to PMM dashboards. Use this to mark deployments, config changes, restarts, or any event that should be visible on monitoring graphs. This is the only write operation in this server — it does not affect any database or agent.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in addAnnotationIn) (*mcp.CallToolResult, any, error) {
		body := map[string]any{"text": in.Text}
		if len(in.Tags) > 0 {
			body["tags"] = in.Tags
		}
		if len(in.ServiceNames) > 0 {
			body["service_names"] = in.ServiceNames
		}
		if in.NodeName != "" {
			body["node_name"] = in.NodeName
		}
		return result(c.Post(ctx, "/v1/management/annotations", body))
	})

	// discover_rds — discover RDS instances available to the PMM server.
	// Read-only: lists candidates, does not add them. PMM's request also
	// accepts AWS keys; this tool deliberately never sends credentials, so PMM
	// uses the AWS credentials of the PMM server itself (e.g. its IAM role).
	mcp.AddTool(s, &mcp.Tool{
		Name:        "discover_rds",
		Description: "Discover AWS RDS and Aurora instances visible to the PMM server's own AWS credentials (for example its EC2 instance role), across all regions. Returns candidates for monitoring; does not add them to PMM.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/management/services:discoverRDS", map[string]any{}))
	})
}
