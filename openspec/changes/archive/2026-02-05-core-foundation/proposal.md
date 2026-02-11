## Why

Ronin has no code yet — just a design document. We need the foundational layer that makes everything else possible: the message protocol, the WebSocket server with agent registry, the agent that connects and sends heartbeats, and a TUI dashboard that shows the fleet. Without this core, no features (shell, file browser, alerts) can be built.

## What Changes

- Add shared message protocol with JSON envelope and heartbeat message type
- Add embedded WebSocket server with agent registry (connect, disconnect, heartbeat tracking)
- Add agent binary that dials out over WSS, sends heartbeats with system metrics, and auto-reconnects with exponential backoff
- Add bubbletea TUI with hacker-aesthetic theme and fleet dashboard view
- Wire both binaries together via `cmd/ronin` and `cmd/ronin-agent` entry points
- Add `go.mod`, dependencies, and `Makefile` for building/cross-compiling

## Capabilities

### New Capabilities
- `protocol`: Message envelope format, serialization, and shared message types (heartbeat for now)
- `server`: Embedded WebSocket server, agent registry (connect/disconnect/status tracking), message routing
- `agent-core`: Agent lifecycle — WSS connection, heartbeat loop with sysinfo, exponential backoff reconnection
- `tui-dashboard`: Bubbletea TUI app shell with hacker theme, fleet table dashboard, basic navigation

### Modified Capabilities
<!-- None — greenfield project -->

## Impact

- **New code**: All packages under `internal/` and `cmd/` — roughly 10-12 new files
- **Dependencies**: bubbletea, lipgloss, bubbles, gorilla/websocket, gopsutil/v3, google/uuid
- **Build**: New `go.mod` and `Makefile` with cross-compile targets (darwin/arm64, darwin/amd64, windows/amd64)
- **No external systems affected**: This is the initial build, nothing exists yet
