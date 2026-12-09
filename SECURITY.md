# Security Policy

## Reporting a vulnerability

If you believe you have found a security vulnerability in `pmm-mcp`, please
report it privately — do **not** open a public GitHub issue.

Send the report by opening a [GitHub private security advisory](https://github.com/aswath-pt/percona-monitoring-mcp/security/advisories/new). Please include:

- A description of the vulnerability and the potential impact.
- Steps to reproduce, or a proof of concept.
- The `pmm-mcp` version (git SHA) and the PMM version you tested against.
- Any suggested fix or mitigation.

We aim to acknowledge new reports within **3 business days** and to provide a
tentative remediation timeline within **10 business days**.

## Scope

Because `pmm-mcp` is read-only by construction, the most interesting classes of
issue are:

- **Data exfiltration paths** — a tool that leaks the `PMM_API_TOKEN` or
  `PMM_MCP_AUTH_TOKEN` through error messages, logs, or MCP responses.
- **Read-only bypass** — a tool that calls a mutating PMM endpoint, or a way
  to trick the client into doing so via unusual parameters.
- **Auth bypass on the HTTP transport** — reaching `/mcp` without a valid
  `Authorization: Bearer` header.
- **SSRF / redirect abuse** — a way to point the client at an attacker-chosen
  URL instead of the configured `PMM_URL`.
- **Container / build-supply-chain issues** — vulnerabilities that ship in
  the distroless image.

## Out of scope

- Vulnerabilities in Percona Monitoring and Management itself. Report those
  against the [pmm repo](https://github.com/percona/pmm) or through Percona's
  main security channel.
- Denial-of-service caused by very large PMM API responses. The client caps
  error-body embedding at 4 KiB; the response body itself is bounded by the
  MCP client, not by this server.

## Supported versions

Only the `main` branch and the latest tagged release receive security fixes.
