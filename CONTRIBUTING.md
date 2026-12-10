# Contributing to pmm-mcp

Thanks for your interest in improving `pmm-mcp`. This document describes how to
propose changes, what we expect from contributions, and the invariants that keep
the server safe to run against production PMM instances.

## The read-only contract

**Every tool exposed by this server MUST be safe to call against a live PMM
instance without changing any state.** That means:

- Only `GET` endpoints and read-style `POST` endpoints (`:get…`, `:list…`,
  `:search`, `:exists`, etc.) may be wired up.
- `POST /…/start`, `PUT`, `DELETE`, and any other mutating endpoint is
  off-limits — even behind a feature flag or configuration knob.
- Prefer the least-privilege endpoint. For example, `/v1/server/settings/readonly`
  is preferred over `/v1/server/settings:get` when both work, because the former
  succeeds with Viewer-only tokens.

Any change that appears to introduce a mutating call must be explicitly
justified in the pull request description. Reviewers will reject additions that
break this contract.

## Development setup

Requires **Go 1.26+**.

```bash
git clone https://github.com/aswath-pt/percona-monitoring-mcp.git
cd percona-monitoring-mcp
go build ./...
go vet ./...
go test ./...
```

Point the server at a PMM instance for manual verification:

```bash
export PMM_URL=https://your-pmm.internal
export PMM_API_TOKEN=glsa_xxxxxxxxxxxxxxxxxxxx
export PMM_VERIFY_TLS=false     # only if PMM uses a self-signed cert
./pmm-mcp                       # stdio transport
```

## Adding a new tool

1. Confirm the endpoint is read-only (see the [Percona PMM API reference](https://percona-pmm.readme.io/reference/)).
2. Pick the right file under `internal/tools/`:
   - `inventory.go` — services, nodes, agents
   - `qan.go` — Query Analytics
   - `advisors.go` — advisor checks, insights, schedules
   - `backups.go` — artifacts, schedules, restore history, locations, logs
   - `server.go` — version, settings, HA, users, alert templates, logs
   - `alerting.go` — alert rules, active alerts, thresholds, notification channels
   - `topology.go` — MongoDB topology, Operations Manager inventory
   - `management.go` — annotations, RDS discovery
   - `rta.go` — Real-Time Analytics
   - `actions.go` — reading action results
   If your tool doesn't fit any of these, add a new `*.go` file and register it
   in `tools.go`.
3. Define an input struct with `json:` and `jsonschema:` tags. The `jsonschema`
   tag is the description the MCP client shows the model — write it as if you're
   telling the model what the parameter is for, not just what it is.
4. Use `pmm.Client.Get` / `pmm.Client.Post`. Never construct HTTP requests
   directly — the client provides retries, timeouts, error wrapping, and the
   `User-Agent` header.
5. Add a table row to the README under the matching section.
6. Add a table-driven test in the same package (see existing patterns).
7. `go vet ./...` and `go test ./...` must pass locally before you push.

## Code style

- `gofmt`-clean (CI enforces).
- Package-level doc comment on every new file (`// Package tools …`).
- Prefer short receiver names and small structs local to each tool.
- Do not swallow errors; wrap them with `fmt.Errorf("…: %w", err)`.
- **Never** log or embed `cfg.APIToken` or `cfg.MCPAuthToken` in errors,
  panics, or metrics. The `pmm.APIError` type is the reference for what is
  safe to expose.

## Commits and pull requests

- Use [Conventional Commits](https://www.conventionalcommits.org/) style:
  `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`.
- Keep each PR focused. A "new tool + a client refactor" belongs in two PRs.
- Rebase (don't merge) `main` into your branch when you need to update.
- Mention which PMM version(s) you tested against.

## Reporting security issues

Do **not** open a public GitHub issue for security problems. See
[SECURITY.md](SECURITY.md).

## Code of conduct

Everyone participating in this project agrees to abide by the
[Code of Conduct](CODE_OF_CONDUCT.md).
