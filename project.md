# Ronin - Remote Monitoring & Management

## Overview

Lightweight RMM for a ~50 device fleet (Windows + macOS). Two binaries, no cloud server required.

- **`ronin`** — TUI + embedded WebSocket server. Runs on operator's machine, exposed via Cloudflare Tunnel.
- **`ronin-agent`** — Runs on endpoints. Dials out to the tunnel URL over WSS. Firewall-friendly.

## Architecture

```
 [Agent 1] ──WSS──┐
 [Agent 2] ──WSS──┼──▶ [Cloudflare Tunnel] ──▶ [ronin TUI + embedded server]
 [Agent N] ──WSS──┘        (free)                 (operator's machine)
```

- Agents always initiate outbound WebSocket connections (no inbound ports needed on endpoints)
- TUI embeds the server on `localhost:9090`, Cloudflare Tunnel exposes it publicly
- All messages use a JSON envelope: `{ "type": "...", "agent_id": "...", "payload": {...} }`
- Agents auto-reconnect with exponential backoff (1s → 2s → 4s → ... → 60s cap)
- Heartbeat + metrics every 30s

## Message Protocol

### Envelope

```json
{
  "type": "heartbeat|shell.req|shell.res|fs.ls.req|fs.ls.res|fs.pull.req|fs.pull.res|fs.push.req|fs.push.res|sw.req|sw.res|alert",
  "id": "uuid",
  "agent_id": "hostname-xxxx",
  "timestamp": "RFC3339",
  "payload": {}
}
```

### Message Types

| Type | Direction | Payload |
|------|-----------|---------|
| `heartbeat` | agent → server | `{ hostname, os, arch, ip, cpu_pct, mem_pct, disk_pct, uptime_secs }` |
| `shell.req` | server → agent | `{ command }` |
| `shell.res` | agent → server | `{ exit_code, stdout, stderr }` |
| `fs.ls.req` | server → agent | `{ path }` |
| `fs.ls.res` | agent → server | `{ entries: [{ name, size, is_dir, mod_time }] }` |
| `fs.pull.req` | server → agent | `{ path }` |
| `fs.pull.res` | agent → server | `{ path, data_b64, size }` |
| `fs.push.req` | server → agent | `{ path, data_b64 }` |
| `fs.push.res` | agent → server | `{ ok, error }` |
| `sw.req` | server → agent | `{}` |
| `sw.res` | agent → server | `{ apps: [{ name, version }] }` |
| `alert` | agent → server | `{ level, metric, value, threshold, message }` |

## Data Structures

### AgentInfo (server-side, in-memory)

```go
type AgentInfo struct {
    ID        string
    Hostname  string
    OS        string
    Arch      string
    IP        string
    CPU       float64
    Mem       float64
    Disk      float64
    Uptime    int64
    Status    string    // "online" | "offline"
    LastSeen  time.Time
    Conn      *websocket.Conn
}
```

### Alert Thresholds (configurable)

| Metric | Warning | Critical |
|--------|---------|----------|
| CPU %  | > 80    | > 95     |
| RAM %  | > 80    | > 95     |
| Disk % | > 75    | > 90     |

## TUI Design

Built with **bubbletea** + **lipgloss** + **bubbles**. Dark background, neon green/cyan accents.

### Views

1. **Dashboard** (default) — Fleet table
   ```
   ┌─ RONIN ──────────────────────────────────────────────────────────┐
   │  ● 47 online  ○ 3 offline                    ▲ 2 alerts        │
   ├──────────────────────────────────────────────────────────────────┤
   │  HOST            OS       IP             CPU  MEM  DISK  STATUS │
   │▶ DESKTOP-A1B2    win      192.168.1.10   23%  45%  67%   ●     │
   │  MACBOOK-PRO-3   darwin   192.168.1.22   12%  38%  54%   ●     │
   │  DESKTOP-C3D4    win      10.0.0.15      91%  82%  43%   ▲     │
   │  IMAC-DESIGN     darwin   192.168.2.5     —    —    —    ○     │
   └──────────────────────────────────────────────────────────────────┘
    [Enter] Detail  [s] Shell  [f] Files  [a] Alerts  [q] Quit
   ```

2. **Agent Detail** — Full info + software inventory for selected agent
3. **Remote Shell** — Interactive command execution on selected agent
4. **File Browser** — Navigate remote filesystem, pull/push files
5. **Alerts Panel** — Active alerts across fleet, sortable by severity

### Key Bindings

| Key | Action |
|-----|--------|
| `j/k` or `↑/↓` | Navigate agents |
| `Enter` | Agent detail view |
| `s` | Open shell on selected agent |
| `f` | Open file browser on selected agent |
| `a` | Toggle alerts panel |
| `Esc` | Back to dashboard |
| `q` | Quit |
| `/` | Filter/search agents |
| `Tab` | Cycle views |

## Project Structure

```
ronin/
├── cmd/
│   ├── ronin/          # TUI + embedded server
│   │   └── main.go
│   └── ronin-agent/    # Agent binary
│       └── main.go
├── internal/
│   ├── protocol/       # Shared message types & envelope
│   │   └── message.go
│   ├── server/         # WebSocket server, agent registry
│   │   ├── server.go
│   │   └── registry.go
│   ├── agent/          # Agent logic: heartbeat, shell, fs, sw
│   │   ├── agent.go
│   │   ├── sysinfo.go
│   │   ├── shell.go
│   │   ├── filesystem.go
│   │   └── software.go
│   └── tui/            # Bubbletea TUI
│       ├── app.go      # Root model, view routing
│       ├── dashboard.go
│       ├── detail.go
│       ├── shell.go
│       ├── filebrowser.go
│       ├── alerts.go
│       └── styles.go   # Lipgloss theme (hacker aesthetic)
├── go.mod
├── go.sum
├── Makefile
└── project.md
```

## Dependencies

```
github.com/charmbracelet/bubbletea     # TUI framework
github.com/charmbracelet/lipgloss      # TUI styling
github.com/charmbracelet/bubbles       # TUI components (table, textinput, etc.)
github.com/gorilla/websocket           # WebSocket
github.com/shirou/gopsutil/v3          # System info (cross-platform)
github.com/google/uuid                 # Message IDs
```

## Build & Cross-Compile

```makefile
# Makefile
VERSION := 0.1.0

build-tui:
	go build -o bin/ronin ./cmd/ronin

build-agent-darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build -o bin/ronin-agent-darwin-arm64 ./cmd/ronin-agent

build-agent-darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build -o bin/ronin-agent-darwin-amd64 ./cmd/ronin-agent

build-agent-windows:
	GOOS=windows GOARCH=amd64 go build -o bin/ronin-agent-windows.exe ./cmd/ronin-agent

build-all: build-tui build-agent-darwin-arm64 build-agent-darwin-amd64 build-agent-windows
```

## Agent Configuration

Agent takes minimal config via flags:

```
ronin-agent --server wss://your-tunnel.trycloudflare.com/ws --interval 30s
```

## Deployment

1. Run `ronin` on operator machine (starts TUI + server on `:9090`)
2. Run `cloudflared tunnel --url http://localhost:9090` (free, no account needed)
3. Deploy `ronin-agent --server wss://<tunnel-url>/ws` on all endpoints
4. Agents connect, heartbeats flow, fleet appears in TUI

## Implementation Order

1. `internal/protocol` — message types, envelope, marshal/unmarshal
2. `internal/server` — WebSocket server, agent registry, message routing
3. `internal/agent` — connect, heartbeat, sysinfo collection
4. `internal/tui/styles.go` — hacker theme
5. `internal/tui/dashboard.go` — fleet table view
6. `cmd/ronin` + `cmd/ronin-agent` — wire it all together, test locally
7. `internal/agent/shell.go` + `internal/tui/shell.go` — remote shell
8. `internal/agent/filesystem.go` + `internal/tui/filebrowser.go` — file ops
9. `internal/agent/software.go` + `internal/tui/detail.go` — software inventory
10. `internal/tui/alerts.go` — threshold alerts
11. Makefile, cross-compile, test with Cloudflare Tunnel
