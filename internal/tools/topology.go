package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerTopology(s *mcp.Server, c *pmm.Client) {
	// get_mongodb_topology — full replica set / cluster topology from PMM's
	// Operations Manager integration. Groups every monitored MongoDB service
	// by environment then cluster, with replica-set state, reachability and
	// load per member.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_mongodb_topology",
		Description: "Get the full MongoDB topology: every monitored MongoDB service grouped by environment and cluster, with replica-set state (primary/secondary/arbiter), reachability, and load per member. Essential for multi-cluster operations and incident triage.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/om/topology", url.Values{}))
	})

	// list_topology_runs — history of PMM topology collection runs.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_topology_runs",
		Description: "List the history of MongoDB topology collection runs with their timestamps and any errors. Use to verify how recently the topology was collected and whether the current view is stale.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/om/topology/runs", url.Values{}))
	})

	// list_inventory_hosts — hosts the OM inventory knows about with their
	// services and observation freshness.
	type listInventoryHostsIn struct {
		NodeIDs []string `json:"node_ids,omitempty" jsonschema:"Optional list of PMM node IDs to filter the results to specific hosts."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_inventory_hosts",
		Description: "List hosts tracked by the PMM Operations Manager inventory, including their services and how current the observations are. Requires the optional PMM Operations Manager service; returns an 'OmService is disabled' error when it is not enabled (use list_nodes/list_services instead).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listInventoryHostsIn) (*mcp.CallToolResult, any, error) {
		if len(in.NodeIDs) > 0 {
			return result(c.Post(ctx, "/v1/om/inventory/hosts", map[string]any{"node_ids": in.NodeIDs}))
		}
		return result(c.Get(ctx, "/v1/om/inventory/hosts", url.Values{}))
	})

	// get_inventory_host — single host detail from OM inventory.
	type getInventoryHostIn struct {
		NodeID string `json:"node_id" jsonschema:"PMM node ID of the host to retrieve."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_inventory_host",
		Description: "Get detailed information for a single host from the PMM Operations Manager inventory, including services on it and observation timestamps.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getInventoryHostIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/om/inventory/hosts/"+in.NodeID, url.Values{}))
	})

	// list_inventory_services — MongoDB services the OM inventory knows about.
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_inventory_services",
		Description: "List MongoDB services tracked by the PMM Operations Manager inventory, including what each last reported and when. Complements the standard list_services tool with OM-specific metadata.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/om/inventory/services", url.Values{}))
	})
}
