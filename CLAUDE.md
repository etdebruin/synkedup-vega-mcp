# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Test Commands

```bash
go build -o synkedup-vega-mcp .    # Build the binary
go test ./...                       # Run all tests
go test -run TestHandleInitialize   # Run a single test
go vet ./...                        # Lint
```

## Environment Variables

The server requires these env vars at runtime:
- `SYNKEDUP_API_URL` - Base URL for the SynkedUp API
- `SYNKEDUP_USERNAME` - Auth username
- `SYNKEDUP_PASSWORD` - Auth password
- `SYNKEDUP_MCP_DEBUG` - (optional) File path to write debug logs of JSON-RPC traffic

## Architecture

This is a **Model Context Protocol (MCP) server** that bridges AI assistants to the SynkedUp business management API. It communicates over **stdio** using JSON-RPC 2.0 — stdout is reserved exclusively for JSON-RPC responses, all logging goes to stderr.

Zero external dependencies (stdlib only).

### Request flow

`main.go` (stdio loop) → `server.go` (method routing) → `handlers.go` (tool execution) → `client.go` (authenticated HTTP) → SynkedUp API

### Key files

- **`types.go`** — All type definitions: JSON-RPC 2.0 protocol types, MCP protocol types (initialize, tools, content blocks), and SynkedUp API response types
- **`server.go`** — MCP message router. Dispatches `initialize`, `tools/list`, and `tools/call` methods. Distinguishes notifications (no ID) from requests
- **`tools.go`** — Tool definitions with JSON Schema. `AllTools()` returns all MCP tool metadata. Read tools and write tools are separated by comment
- **`handlers.go`** — `ToolHandlers` map connects tool names to handler functions. Each handler extracts args, calls the API client, and returns raw JSON. Argument helpers (`stringArg`, `intArg`, `boolArg`, `floatArg`, `arrayArg`) handle JSON type coercion
- **`auth.go`** — JWT authentication with automatic token refresh (refreshes within 1 hour of expiry)
- **`client.go`** — HTTP client with `Get`, `Post`, `Delete` methods that auto-attach Bearer tokens

### Adding a new tool

1. Add the `MCPTool` definition in `tools.go` (in `AllTools()`)
2. Write the handler function in `handlers.go`
3. Register the handler in the `ToolHandlers` map in `handlers.go`
4. Update the expected tool count in `TestHandleToolsList` in `server_test.go`

### SynkedUp API endpoints used

- `/api/token` — Auth
- `/api/customers`, `/api/customers/{id}`, `/api/customers/tags` — Customer CRUD
- `/api/calendar/open`, `/api/calendar`, `/api/calendar/{id}` — Projects list and calendar events
- `/api/jobs/{id}`, `/api/jobs/{id}/visits` — Project/job details
- `/api/projects/create`, `/api/projects/{id}` — Project create/delete
- `/api/items`, `/api/items/{id}` — Catalog items
- `/api/users`, `/api/users/active` — Users
