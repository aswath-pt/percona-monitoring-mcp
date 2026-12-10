// Command pmm-mcp is a read-only MCP server for Percona Monitoring and
// Management (PMM). It is a faithful Go port of the Python FastMCP server.
package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aswath-pt/percona-monitoring-mcp/internal/config"
	"github.com/aswath-pt/percona-monitoring-mcp/internal/pmm"
	"github.com/aswath-pt/percona-monitoring-mcp/internal/tools"
)

const instructions = "Read-only MCP server for Percona Monitoring and Management (PMM). " +
	"Provides tools to inspect database services, query performance analytics, " +
	"health check results, backup status, and PMM server configuration. " +
	"No write or mutating operations are available."

func main() {
	cfg := config.Load()

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}

	server := mcp.NewServer(
		&mcp.Implementation{Name: "pmm", Version: "0.1.0"},
		&mcp.ServerOptions{Instructions: instructions},
	)

	client := pmm.New(cfg)
	tools.RegisterAll(server, client)

	switch cfg.Transport {
	case "http":
		runHTTP(cfg, server)
	default:
		if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}
}

func runHTTP(cfg *config.Config, server *mcp.Server) {
	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		nil,
	)
	guarded := bearerMiddleware(cfg.MCPAuthToken, handler)

	mux := http.NewServeMux()
	mux.Handle("/mcp", guarded)
	mux.Handle("/mcp/", guarded)

	addr := cfg.Host + ":" + strconv.Itoa(cfg.Port)
	if !cfg.VerifyTLS {
		log.Println("WARNING: TLS verification disabled (PMM_VERIFY_TLS=false) — do not use in production")
	}
	if cfg.Host == "0.0.0.0" {
		log.Println("WARNING: PMM_HOST=0.0.0.0 — server is reachable on all interfaces; ensure TLS termination is in front")
	}
	log.Printf("PMM MCP server (http) listening on %s/mcp", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("http server error: %v", err)
	}
}

// bearerMiddleware enforces a static Bearer token on every request.
// Uses constant-time comparison to prevent timing-oracle attacks.
func bearerMiddleware(token string, next http.Handler) http.Handler {
	if len(token) == 0 {
		panic("bearerMiddleware: token must not be empty")
	}
	expected := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare(got, expected) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Unauthorized — valid Bearer token required"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
