## 1. Project Setup

- [x] 1.1 Initialize Go module (`go mod init`) and add all dependencies (bubbletea, lipgloss, bubbles, gorilla/websocket, gopsutil/v3, google/uuid)
- [x] 1.2 Create project directory structure (`cmd/ronin/`, `cmd/ronin-agent/`, `internal/protocol/`, `internal/server/`, `internal/agent/`, `internal/tui/`)
- [x] 1.3 Create Makefile with build targets (build-tui, build-agent-darwin-arm64, build-agent-darwin-amd64, build-agent-windows, build-all)

## 2. Message Protocol

- [x] 2.1 Implement message envelope struct (`Envelope` with Type, ID, AgentID, Timestamp, Payload as `json.RawMessage`) in `internal/protocol/message.go`
- [x] 2.2 Add message type constants (`TypeHeartbeat`) and heartbeat payload struct (`HeartbeatPayload` with hostname, os, arch, ip, cpu_pct, mem_pct, disk_pct, uptime_secs)
- [x] 2.3 Add helper functions: `NewEnvelope(msgType, agentID string, payload interface{}) (*Envelope, error)` and `ParsePayload[T any](env *Envelope) (*T, error)`

## 3. Server

- [x] 3.1 Implement agent registry (`Registry` struct with `sync.RWMutex`-protected map of `AgentInfo`) in `internal/server/registry.go` — methods: Register, Update, Remove, List, agent-by-ID lookup
- [x] 3.2 Implement WebSocket server in `internal/server/server.go` — HTTP server, `/ws` upgrade handler, per-connection read pump, message routing by type
- [x] 3.3 Add heartbeat handler: parse heartbeat payload, update registry, send snapshot to TUI channel
- [x] 3.4 Add offline detection: background goroutine with ticker that checks last-seen times and marks agents offline after 90s

## 4. Agent

- [x] 4.1 Implement system metrics collection in `internal/agent/sysinfo.go` using gopsutil — CPU%, memory%, disk%, uptime, hostname, OS, arch, local IP
- [x] 4.2 Implement agent core in `internal/agent/agent.go` — ID generation (`hostname-xxxx`), WebSocket connection, heartbeat loop (immediate + interval), graceful shutdown on SIGINT/SIGTERM
- [x] 4.3 Implement exponential backoff reconnection logic — 1s initial, double on failure, 60s cap, reset on success

## 5. TUI

- [x] 5.1 Define hacker-aesthetic theme in `internal/tui/styles.go` — dark background, neon green/cyan accents, styles for header, table rows, status indicators, footer
- [x] 5.2 Implement dashboard model in `internal/tui/dashboard.go` — fleet table (HOST, OS, IP, CPU, MEM, DISK, STATUS columns), status bar with online/offline counts, key hints footer
- [x] 5.3 Implement TUI app shell in `internal/tui/app.go` — root bubbletea model, view routing, 1-second refresh ticker, agent data channel integration, j/k and arrow key navigation, q to quit

## 6. Entry Points & Wiring

- [x] 6.1 Wire `cmd/ronin-agent/main.go` — parse `--server` and `--interval` flags, create and run agent
- [x] 6.2 Wire `cmd/ronin/main.go` — start server in background goroutine, start TUI with bubbletea, pass agent update channel between server and TUI
- [x] 6.3 End-to-end local test: start `ronin`, start one or more `ronin-agent --server ws://localhost:9090/ws`, verify agents appear in dashboard with live metrics
