package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerInventory(s *mcp.Server, c *pmm.Client) {
	// list_services
	type listServicesIn struct {
		ServiceType   string `json:"service_type,omitempty" jsonschema:"Filter by database type: MYSQL, MONGODB, POSTGRESQL, PROXYSQL, HAPROXY, EXTERNAL, VALKEY (or the full PMM enum, e.g. SERVICE_TYPE_MYSQL_SERVICE)."`
		NodeID        string `json:"node_id,omitempty" jsonschema:"Return only services running on this node."`
		ExternalGroup string `json:"external_group,omitempty" jsonschema:"Filter by external group name."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_services",
		Description: "List all monitored database services.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listServicesIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.ServiceType != "" {
			q.Set("service_type", enumName("SERVICE_TYPE_", "_SERVICE", in.ServiceType))
		}
		if in.NodeID != "" {
			q.Set("node_id", in.NodeID)
		}
		if in.ExternalGroup != "" {
			q.Set("external_group", in.ExternalGroup)
		}
		return result(c.Get(ctx, "/v1/inventory/services", q))
	})

	// get_service
	type getServiceIn struct {
		ServiceID string `json:"service_id" jsonschema:"The service ID (e.g. /service_id/abc123)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_service",
		Description: "Get details of a specific monitored service by its ID.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getServiceIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/inventory/services/"+seg(in.ServiceID), nil))
	})

	// list_active_service_types
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_active_service_types",
		Description: "List all distinct service types that are currently active in PMM.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/inventory/services:getTypes", map[string]any{}))
	})

	// list_nodes
	type listNodesIn struct {
		NodeType string `json:"node_type,omitempty" jsonschema:"Filter by node type: GENERIC, CONTAINER, REMOTE, REMOTE_RDS, REMOTE_AZURE_DATABASE (or the full PMM enum, e.g. NODE_TYPE_GENERIC_NODE)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_nodes",
		Description: "List all nodes registered in PMM.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listNodesIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.NodeType != "" {
			q.Set("node_type", enumName("NODE_TYPE_", "_NODE", in.NodeType))
		}
		return result(c.Get(ctx, "/v1/inventory/nodes", q))
	})

	// get_node
	type getNodeIn struct {
		NodeID string `json:"node_id" jsonschema:"The node ID."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_node",
		Description: "Get details of a specific node by its ID.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getNodeIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/inventory/nodes/"+seg(in.NodeID), nil))
	})

	// list_agents
	type listAgentsIn struct {
		ServiceID string `json:"service_id,omitempty" jsonschema:"Return only agents monitoring this service."`
		NodeID    string `json:"node_id,omitempty" jsonschema:"Return only agents running on this node."`
		AgentType string `json:"agent_type,omitempty" jsonschema:"Filter by agent type, e.g. MYSQLD_EXPORTER, NODE_EXPORTER, QAN_MYSQL_PERFSCHEMA_AGENT (or the full PMM enum, e.g. AGENT_TYPE_MYSQLD_EXPORTER)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_agents",
		Description: "List monitoring agents, optionally filtered by service or node.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listAgentsIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.ServiceID != "" {
			q.Set("service_id", in.ServiceID)
		}
		if in.NodeID != "" {
			q.Set("node_id", in.NodeID)
		}
		if in.AgentType != "" {
			q.Set("agent_type", enumName("AGENT_TYPE_", "", in.AgentType))
		}
		return result(c.Get(ctx, "/v1/inventory/agents", q))
	})

	// get_agent
	type getAgentIn struct {
		AgentID string `json:"agent_id" jsonschema:"The agent ID."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_agent",
		Description: "Get details of a specific agent by its ID.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getAgentIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/inventory/agents/"+seg(in.AgentID), nil))
	})

	// get_agent_logs
	type getAgentLogsIn struct {
		AgentID string `json:"agent_id" jsonschema:"The agent ID to fetch logs for."`
		Limit   int    `json:"limit,omitempty" jsonschema:"Maximum number of log lines to return (default 1000)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_agent_logs",
		Description: "Retrieve recent log lines from a PMM agent. Useful for diagnosing agent issues.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getAgentLogsIn) (*mcp.CallToolResult, any, error) {
		limit := in.Limit
		if limit == 0 {
			limit = 1000
		}
		return result(c.Get(ctx, "/v1/inventory/agents/"+seg(in.AgentID)+"/logs", url.Values{"limit": {intToStr(limit)}}))
	})

	// list_agent_versions
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_agent_versions",
		Description: "List installed pmm-agent versions and their update severity. Use to spot agents that lag behind the server.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/management/agents/versions", url.Values{}))
	})
}
