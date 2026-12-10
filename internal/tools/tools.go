// Package tools registers the read-only PMM MCP tools onto an MCP server.
package tools

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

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

// seg escapes a caller-supplied ID for use as a single URL path segment, so
// an ID cannot add path segments or a query string to a PMM request.
func seg(id string) string { return url.PathEscape(id) }

// enumName turns a short enum value such as "mysql" into PMM's full protobuf
// enum name, e.g. enumName("SERVICE_TYPE_", "_SERVICE", "mysql") returns
// "SERVICE_TYPE_MYSQL_SERVICE". Values already in full form pass through.
func enumName(prefix, suffix, v string) string {
	v = strings.ToUpper(strings.TrimSpace(v))
	if v == "" || strings.HasPrefix(v, prefix) {
		return v
	}
	v = strings.TrimSuffix(v, suffix)
	return prefix + v + suffix
}

// filterItems keeps only the entries of the array at listKey whose field
// equals want. Used where PMM's list endpoint takes no filter parameters.
func filterItems(raw json.RawMessage, err error, listKey, field, want string) (json.RawMessage, error) {
	if err != nil || want == "" {
		return raw, err
	}
	var doc map[string]json.RawMessage
	if e := json.Unmarshal(raw, &doc); e != nil {
		return nil, fmt.Errorf("decode PMM response: %w", e)
	}
	var items []map[string]any
	if v, ok := doc[listKey]; ok {
		if e := json.Unmarshal(v, &items); e != nil {
			return nil, fmt.Errorf("decode %s: %w", listKey, e)
		}
	}
	kept := make([]map[string]any, 0, len(items))
	for _, it := range items {
		if s, _ := it[field].(string); s == want {
			kept = append(kept, it)
		}
	}
	b, e := json.Marshal(kept)
	if e != nil {
		return nil, e
	}
	doc[listKey] = b
	return json.Marshal(doc)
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
