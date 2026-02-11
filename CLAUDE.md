# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What Is Ronin

Lightweight RMM (Remote Monitoring & Management) for a ~50 device fleet (Windows + macOS). Two Go binaries:

- **`ronin`** — TUI dashboard + embedded WebSocket server on `localhost:9090`, exposed via Cloudflare Tunnel
- **`ronin-agent`** — Runs on endpoints, dials out over WSS (outbound only, firewall-friendly)

Agents connect to the server, send heartbeats with system metrics every 30s, and the TUI renders a real-time fleet dashboard. Agent state persists to a local SQLite database (`~/.ronin/ronin.db`); the in-memory registry is pre-populated from the store on startup.

## Build Commands

```bash
make build-tui                    # Build TUI+server → bin/ronin
make build-agent-darwin-arm64     # Cross-compile agent for macOS ARM
make build-agent-darwin-amd64     # Cross-compile agent for macOS Intel
make build-agent-windows          # Cross-compile agent for Windows
make build-all                    # Build everything
```

Both binaries inject `VERSION` via ldflags (`-X main.Version=$(VERSION)`).

There are no tests, no linter config, and no CI pipeline.

## Architecture

```
[Agents] ──WSS──▶ [Cloudflare Tunnel] ──▶ [ronin TUI + embedded server]
```

### Two Binaries, Shared Protocol

- `cmd/ronin/main.go` — Creates a signal-aware context (`SIGINT`/`SIGTERM`), starts the server in a goroutine with error propagation via `errCh`, then runs the bubbletea TUI. A watcher goroutine handles signal or server crash → `p.Quit()`. TUI exits first (restores terminal), then `srv.Shutdown()` cleans up. Server actions (dismiss, rename, pushUpdate, openShell) are passed to the TUI via a `ServerActions` struct.
- `cmd/ronin-agent/main.go` — Subcommands: default (run as OS service), `install`, `uninstall`, `update`. Uses `kardianos/service` for cross-platform service management. Direct mode (with `--server` flag) uses `signal.NotifyContext` for clean shutdown.

### Internal Packages

- **`internal/protocol`** — JSON envelope (`{type, id, agent_id, timestamp, payload}`) and typed payloads. Generic `ParsePayload[T]` for unmarshaling. Message types: `heartbeat`, `update.start`, `update.request`, `update.none`, `shell.open`, `shell.ready`, `shell.close`.
- **`internal/server`** — WebSocket server (`/ws` and `/ws/tunnel` endpoints), `Registry` (thread-safe agent map with `sync.RWMutex`), `TunnelManager` (SSH tunnels for remote shell), `EventLog` (recent activity ring). `Start(ctx)` accepts a context; offline detection runs every 10s, marks agents stale after 90s, purges after 1h.
- **`internal/store`** — SQLite persistence (`~/.ronin/ronin.db`, WAL mode). Tables: `agent_snapshots` (last heartbeat per agent), `metrics` (CPU/Mem/Disk time series), `aliases` (agent nicknames). Pruning removes data older than 7 days.
- **`internal/agent`** — Agent connect loop with 5s reconnect. Heartbeat collects: sysinfo (`gopsutil`), device info (platform-specific: `device_darwin.go`, `device_windows.go`, `device_linux.go`), geo (public IP + city/country via external API, cached), compliance (firewall, encryption, pending updates). Identity persisted in `~/.ronin-agent-id`. Config at `/etc/ronin-agent/config.json` (unix) or `%ProgramData%\ronin-agent\config.json` (windows). Self-update via `minio/selfupdate`. Embedded SSH server (`gliderlabs/ssh`) for remote shell via WebSocket tunnel.
- **`internal/tui`** — Bubbletea app with views: Splash → Dashboard → Detail → Hacking (shell animation). Matrix-rain screensaver after 120s idle. Hacker aesthetic: dark bg, neon green/cyan accents (lipgloss styles in `styles.go`).

### Server↔TUI Communication

The server sends snapshots to the TUI through two channels: `Updates` (agent list) and `Events` (activity log). The TUI polls these channels using bubbletea commands.

### Agent Registry

`RingBuffer` (capacity 60) stores CPU/Mem/Disk history per agent for sparkline charts in the detail view. Agents are identified by `hostname-XXXX` (4 hex chars). On startup, the registry loads persisted snapshots and metrics from the SQLite store.

## OpenSpec

This project uses OpenSpec for structured change management. Specs live in `openspec/specs/` (one directory per component with a `spec.md`). Changes go through a proposal → design → specs → tasks workflow, tracked in `openspec/changes/`. Archived changes are in `openspec/changes/archive/`.

## Key Bindings (TUI)

Dashboard: `j/k` navigate, `Enter` detail, `r` rename, `d` dismiss offline, `m` screensaver, `q` quit (with confirm).
Detail: `Esc` back, `s` shell, `u` push update, `m` screensaver, `q` quit.
