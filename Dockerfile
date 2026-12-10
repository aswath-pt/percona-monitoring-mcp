# ── Build stage ───────────────────────────────────────────────────────────
FROM golang:1.26 AS builder

WORKDIR /src

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build a static binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /pmm-mcp .

# ── Runtime stage ─────────────────────────────────────────────────────────
# distroless/static ships CA certificates (needed for HTTPS to PMM) and nothing else.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /pmm-mcp /pmm-mcp

# PMM connection (required)
ENV PMM_URL="" \
    PMM_API_TOKEN="" \
    PMM_VERIFY_TLS="true" \
    PMM_TIMEOUT_SECONDS="30" \
    PMM_DEFAULT_TIME_RANGE="1h"

# Transport: "stdio" (default, for Claude Desktop) or "http" (for streaming clients)
ENV PMM_TRANSPORT="stdio" \
    PMM_HOST="127.0.0.1" \
    PMM_PORT="9000" \
    PMM_MCP_AUTH_TOKEN=""

EXPOSE 9000

ENTRYPOINT ["/pmm-mcp"]
