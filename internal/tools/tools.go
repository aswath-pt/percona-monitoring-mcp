// Package tools registers the read-only PMM MCP tools onto an MCP server.
package tools

import (
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

// noInput is used for tools that take no arguments.
type noInput struct{}

// result wraps a raw PMM JSON response as MCP text content, matching the
// Python implementation which returns the decoded JSON to the caller.
func result(raw json.RawMessage, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}},
	}, nil, nil
}

// RegisterAll wires up every tool group onto the server.
func RegisterAll(s *mcp.Server, c *pmm.Client) {
	registerInventory(s, c)
	registerQAN(s, c)
	registerAdvisors(s, c)
	registerBackups(s, c)
	registerServer(s, c)
	registerRTA(s, c)
	registerActions(s, c)
	registerAlerting(s, c)
	registerTopology(s, c)
	registerManagement(s, c)
	registerMetrics(s, c)
}
