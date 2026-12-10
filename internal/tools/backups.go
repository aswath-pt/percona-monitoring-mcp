package tools

import (
	"context"
	"net/url"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
)

func registerBackups(s *mcp.Server, c *pmm.Client) {
	// list_backup_artifacts
	type listArtifactsIn struct {
		ServiceID string `json:"service_id,omitempty" jsonschema:"Filter to artifacts for a specific service."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_backup_artifacts",
		Description: "List all backup artifacts (completed backups) stored in PMM.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listArtifactsIn) (*mcp.CallToolResult, any, error) {
		// PMM's ListArtifacts takes no filters, so filter here.
		raw, err := c.Get(ctx, "/v1/backups/artifacts", nil)
		return result(filterItems(raw, err, "artifacts", "service_id", in.ServiceID))
	})

	// list_scheduled_backups
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_scheduled_backups",
		Description: "List all scheduled backup jobs with their frequency, retention, and status.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/backups/scheduled", url.Values{}))
	})

	// list_restore_history
	type listRestoresIn struct {
		ServiceID string `json:"service_id,omitempty" jsonschema:"Filter to restores for a specific service."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_restore_history",
		Description: "List restore operations history.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listRestoresIn) (*mcp.CallToolResult, any, error) {
		// PMM's ListRestores takes no filters, so filter here.
		raw, err := c.Get(ctx, "/v1/backups/restores", nil)
		return result(filterItems(raw, err, "items", "service_id", in.ServiceID))
	})

	// list_pitr_timeranges
	type listPitrIn struct {
		ArtifactID string `json:"artifact_id" jsonschema:"The artifact ID to query PITR ranges for."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_pitr_timeranges",
		Description: "List available Point-in-Time Recovery (PITR) ranges for a backup artifact.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listPitrIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/backups/artifacts/"+seg(in.ArtifactID)+"/pitr-timeranges", url.Values{}))
	})

	// list_backup_locations
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_backup_locations",
		Description: "List all configured backup storage locations (S3, filesystem, etc.).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/backups/locations", url.Values{}))
	})

	// list_artifact_compatible_services
	type compatIn struct {
		ArtifactID string `json:"artifact_id" jsonschema:"The backup artifact ID."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_artifact_compatible_services",
		Description: "List services that are compatible for restore from a given backup artifact.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in compatIn) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/backups/"+seg(in.ArtifactID)+"/compatible-services", url.Values{}))
	})

	// get_backup_logs
	type getBackupLogsIn struct {
		ArtifactID string `json:"artifact_id" jsonschema:"The backup artifact ID whose tool logs should be returned."`
		Offset     int    `json:"offset,omitempty" jsonschema:"Byte offset into the log stream."`
		Limit      int    `json:"limit,omitempty" jsonschema:"Maximum number of log lines to return."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_backup_logs",
		Description: "Retrieve the raw tool logs from a completed or failed backup artifact. Use this to diagnose backup failures.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getBackupLogsIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.Offset > 0 {
			q.Set("offset", intToStr(in.Offset))
		}
		if in.Limit > 0 {
			q.Set("limit", intToStr(in.Limit))
		}
		return result(c.Get(ctx, "/v1/backups/"+seg(in.ArtifactID)+"/logs", q))
	})

	// get_restore_logs
	type getRestoreLogsIn struct {
		RestoreID string `json:"restore_id" jsonschema:"The restore operation ID whose tool logs should be returned."`
		Offset    int    `json:"offset,omitempty" jsonschema:"Byte offset into the log stream."`
		Limit     int    `json:"limit,omitempty" jsonschema:"Maximum number of log lines to return."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_restore_logs",
		Description: "Retrieve the raw tool logs from a restore operation. Use this to diagnose restore failures.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getRestoreLogsIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.Offset > 0 {
			q.Set("offset", intToStr(in.Offset))
		}
		if in.Limit > 0 {
			q.Set("limit", intToStr(in.Limit))
		}
		return result(c.Get(ctx, "/v1/backups/restores/"+seg(in.RestoreID)+"/logs", q))
	})
}

func intToStr(n int) string { return strconv.Itoa(n) }
