## Why

Ronin manages a fleet of ~50 devices but has no way to remotely access a shell on any agent. When troubleshooting or performing ad-hoc tasks, operators must rely on separate SSH/RDP setups. Adding remote shell capability via the existing WebSocket infrastructure eliminates this gap — agents are already connected, so tunneling SSH over WebSocket is a natural extension.

## What Changes

- Agents embed an SSH server (gliderlabs/ssh) that spawns a PTY-backed shell (zsh on macOS, PowerShell on Windows, bash on Linux)
- When a shell is requested, the agent dials a **second** outbound WebSocket (`/ws/tunnel`) dedicated to binary tunnel data, keeping it separate from the heartbeat/control connection
- The server bridges a local TCP port to the agent's tunnel WebSocket, so the operator can `ssh localhost:<port>` from their real terminal
- The TUI detail view gains a `[s] Shell` action that triggers the tunnel setup and displays a "hacking" animation while connecting, then reveals the SSH command
- New protocol message types: `shell.open` (server → agent), `shell.ready` (agent → server), `shell.close` (bidirectional)
- One tunnel per agent at a time; tunnels clean up automatically when SSH disconnects or the agent goes offline

## Capabilities

### New Capabilities
- `remote-shell`: Embedded SSH server on agents, WebSocket tunnel transport, TCP-WS bridge on the server, and TUI shell activation flow with hacking animation

### Modified Capabilities
- `protocol`: New message types (`shell.open`, `shell.ready`, `shell.close`) added to the protocol envelope system
- `server`: New `/ws/tunnel` endpoint, tunnel manager, and `OpenShell` method added to server
- `agent-core`: Agent handles `shell.open` messages and dials tunnel WebSocket; write mutex added for concurrent WS writes

## Impact

- **New dependencies**: `github.com/gliderlabs/ssh`, `github.com/aymanbagabas/go-pty`, updated `golang.org/x/crypto`
- **New files**: `internal/server/tunnel.go`, `internal/agent/shell.go`, `internal/tui/hacking.go`
- **Modified files**: `internal/protocol/message.go`, `internal/server/server.go`, `internal/agent/agent.go`, `internal/tui/app.go`, `internal/tui/styles.go`, `cmd/ronin/main.go`, `go.mod`
- **Security**: SSH server accepts any password (tunnel itself is auth'd via WebSocket token); host key is ephemeral per session
- **Platform**: Works cross-platform — PTY abstraction handles Unix PTY and Windows ConPTY
