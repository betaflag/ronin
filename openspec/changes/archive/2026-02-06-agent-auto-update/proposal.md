## Why

Updating 50 agents manually (copy binary, SSH, restart) is tedious. The server already has a persistent WebSocket to every agent — we should use it to push new binaries directly from the TUI. Agents should also be able to pull updates on demand via `ronin-agent update`.

## What Changes

- Agent gains a read loop — a goroutine that reads messages from the server over the existing WebSocket (currently agent only writes). This is the foundation for all future server→agent commands.
- New `update.start` message type — server sends the binary as a binary WebSocket frame, agent applies it using `minio/selfupdate` and exits (service manager restarts with new binary)
- New `update.request` / `update.none` message types — agent can ask server for the latest version (pull model)
- Agent version — baked in at build time via `-ldflags`, included in heartbeat so the TUI can display it
- TUI trigger — keybind on detail view to push a local binary file to the selected agent
- `ronin-agent update` subcommand — connects to server, requests update, applies if newer

## Capabilities

### New Capabilities
- `agent-update`: Agent-side update logic — receive binary via push or pull, apply using minio/selfupdate, exit for service manager restart
- `agent-read-loop`: Agent read loop — goroutine that reads and dispatches server→agent messages

### Modified Capabilities
- `protocol`: New `update.start`, `update.request`, `update.none` message types; version field added to heartbeat payload
- `agent-core`: Agent runs a read loop alongside the heartbeat sender in each session; `update` subcommand added
- `server`: Server can send messages to a specific agent; handles update requests
- `agent-detail-view`: Detail view shows agent version and has update keybind

## Impact

- `internal/protocol/message.go` — new message type constants, version field in HeartbeatPayload
- `internal/agent/agent.go` — read loop goroutine in runSession, version field
- `internal/agent/update.go` — new file: apply update using minio/selfupdate
- `internal/agent/service.go` — version variable, update subcommand routing
- `internal/server/registry.go` — Send method, AgentInfo.Version field
- `internal/server/server.go` — PushUpdate handler, update request handler
- `internal/tui/detail.go` — version display, update keybind
- `internal/tui/app.go` — wire update action
- `cmd/ronin-agent/main.go` — version variable, update subcommand
- `Makefile` — ldflags for version injection
- `go.mod` — add `github.com/minio/selfupdate`
