## Why

The WebSocket server has no authentication. Anyone who discovers the Cloudflare Tunnel URL can connect a rogue agent, impersonate existing agents by sending heartbeats with arbitrary `agent_id` values, or receive update binaries pushed by the operator. Since the server is exposed on a public tunnel, a shared-secret token is the minimum viable protection.

## What Changes

- Server accepts an optional `--token` flag. When set, the server validates an `Authorization: Bearer <token>` header on every WebSocket upgrade request and rejects connections with HTTP 401 if the token is missing or wrong. When not set, auth is disabled and the server logs a warning.
- Agent sends the token as an `Authorization` header during the WebSocket dial. The token is stored in `config.json` alongside the server URL and passed via `--token` flag during `install`.
- The `update` subcommand also sends the token (read from config) when connecting.

## Capabilities

### New Capabilities
- `websocket-auth`: Pre-shared token authentication for the WebSocket endpoint. Covers server-side validation, agent-side token sending, and config storage.

### Modified Capabilities
- `server`: WebSocket endpoint now optionally requires a Bearer token before upgrading connections.
- `agent-core`: WebSocket dial now includes an Authorization header when a token is configured.
- `agent-config`: Config file gains a `token` field. The `install` subcommand gains a `--token` flag.

## Impact

- **Code**: `internal/server/server.go` (auth check before upgrade), `internal/agent/agent.go` (dial with header), `internal/agent/config.go` (new field), `internal/agent/pull.go` (dial with header), `cmd/ronin/main.go` (parse `--token` flag), `cmd/ronin-agent/main.go` (parse `--token` flag on install).
- **Config**: `config.json` gains `"token"` field. Existing configs without it continue to work (empty token = no auth sent).
- **Deployment**: Operators must add `--token` to both `ronin` and `ronin-agent install` commands. Existing agents without a token will be rejected if the server enables auth.
