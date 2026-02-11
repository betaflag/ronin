# Ronin

Lightweight Remote Monitoring & Management for small fleets. Two binaries, one local SQLite database, no cloud server.

```
 [Agent 1] ──WSS──┐
 [Agent 2] ──WSS──┼──▶ [Cloudflare Tunnel] ──▶ [ronin TUI + server]
 [Agent N] ──WSS──┘        (free)               (your machine)
```

**`ronin`** runs on your machine — a terminal dashboard with an embedded WebSocket server.
**`ronin-agent`** runs on endpoints — dials out over WSS, sends heartbeats every 30s. Outbound only, no firewall changes needed.

Cloudflare Tunnel bridges the two (free, no account required).

## Dashboard

```
╭───────────────────────────────────────────────────────────────────╮
│ ██▀▀█ █▀▀█ █▀▀▄ ▀█▀ █▀▀▄          NODES  ● 47 online  ○ 3 off     │
│ █▄▄▀ █  █ █  █  █  █  █         UPLINK  ws://localhost:9090       │
│ ▀ ▀▀ ▀▀▀▀ ▀  ▀ ▀▀▀ ▀  ▀           TIME  2026-02-09 14 23 01       │
├─[ FLEET ]─────────────────────────────────────────────────────────┤
│                                                                   │
│   HOST              OS          LOCATION        CPU  MEM  DISK    │
│ ▶ DESKTOP-A1B2      Windows 11  New York, US    ██░░ █░░░ █░░░    │
│   MACBOOK-PRO-3     macOS 15.2  London, UK      █░░░ ██░░ █░░░    │
│   IMAC-DESIGN       macOS 15.2  —                —    —    —      │
│                                                                   │
╭─[ EVENTS ]────────────────────────────────────────────────────────╮
│                                                                   │
│  14:23:01  ● DESKTOP-A1B2     [HEARTBEAT]  cpu:23% mem:45%        │
│  14:22:58  ● MACBOOK-PRO-3    [CONNECT]                           │
│                                                                   │
╰───────────────────────────────────────────────────────────────────╯
 [Enter] Detail   [s] Shell   [r] Rename   [m] Matrix   [q] Quit
```

The detail view shows per-agent info with sparkline history charts, device hardware, compliance posture, geolocation, and version.

## Quick Start

### 1. Build

```bash
make build-all
```

This produces:
- `bin/ronin` — TUI + server (macOS ARM)
- `bin/ronin-agent-darwin-arm64` — macOS Apple Silicon agent
- `bin/ronin-agent-darwin-amd64` — macOS Intel agent
- `bin/ronin-agent-windows.exe` — Windows agent

### 2. Run the server

```bash
./bin/ronin --token YOUR_SECRET
```

Starts the TUI and WebSocket server on `localhost:9090`. The `--token` flag enables authentication — only agents with the matching token can connect. Agent state persists to `~/.ronin/ronin.db` (SQLite) across restarts.

### 3. Expose via Cloudflare Tunnel

```bash
cloudflared tunnel --url http://localhost:9090
```

Note the generated `*.trycloudflare.com` URL.

### 4. Deploy agents

On each endpoint, copy the appropriate agent binary and install as an OS service:

```bash
# macOS / Linux
sudo ./ronin-agent install --server wss://YOUR-TUNNEL.trycloudflare.com/ws --token YOUR_SECRET

# Windows (run as Administrator)
ronin-agent.exe install --server wss://YOUR-TUNNEL.trycloudflare.com/ws --token YOUR_SECRET
```

The agent installs itself as a system service, starts automatically on boot, and reconnects if the connection drops.

To uninstall:

```bash
sudo ./ronin-agent uninstall
```

## Agent Features

- **Heartbeat** — hostname, OS, architecture, CPU/memory/disk usage, uptime (every 30s)
- **Geolocation** — public IP, city, and country (cached, via external API)
- **Device info** — hardware model, serial number, manufacturer (platform-specific collection)
- **Compliance** — firewall status, disk encryption, pending OS updates
- **Remote shell** — embedded SSH server tunneled over WebSocket, accessible from the TUI
- **Persistent identity** — agent ID stored in `~/.ronin-agent-id`, survives reinstalls
- **Authentication** — pre-shared token via `Authorization: Bearer` header, validated before WebSocket upgrade
- **Self-update** — server can push new binaries over the WebSocket connection
- **OS service** — runs as a managed service via `kardianos/service` (launchd on macOS, Windows Service on Windows)

## TUI Key Bindings

| Key | Dashboard | Detail |
|-----|-----------|--------|
| `j/k` or `↑/↓` | Navigate agents | — |
| `Enter` | Open agent detail | — |
| `Esc` | — | Back to dashboard |
| `r` | Rename agent | — |
| `d` | Dismiss offline agent | — |
| `s` | Open remote shell | Open remote shell |
| `u` | — | Push update to agent |
| `m` | Matrix screensaver | Matrix screensaver |
| `q` | Quit (with confirmation) | Quit (with confirmation) |

## Agent Configuration

Config is stored at:
- **macOS/Linux:** `/etc/ronin-agent/config.json`
- **Windows:** `%ProgramData%\ronin-agent\config.json`

```json
{
  "server": "wss://your-tunnel.trycloudflare.com/ws",
  "interval": "30s",
  "token": "YOUR_SECRET"
}
```

Both `--interval` and `--token` are optional during install. Interval defaults to 30s. When no token is set, the agent connects without authentication.

## Requesting an Update

Agents can request a self-update from the server:

```bash
./ronin-agent update
```

Or push an update from the TUI by pressing `u` in the detail view (requires the server to have an update binary configured).

## CI / Releases

GitHub Actions workflows are included:

- **CI** (`.github/workflows/ci.yml`) — runs `go vet` and compiles both binaries on every push and pull request.
- **Release** (`.github/workflows/release.yml`) — triggered by pushing a `v*` tag. Cross-compiles all binaries with the version baked in and creates a GitHub Release with the artifacts attached.

```bash
git tag v0.2.0
git push origin v0.2.0
# → GitHub Release created with all binaries
```

## Project Structure

```
cmd/ronin/          TUI + embedded server entry point
cmd/ronin-agent/    Agent binary entry point
internal/protocol/  JSON message envelope and typed payloads
internal/server/    WebSocket server, agent registry, tunnel manager, event log
internal/store/     SQLite persistence — agent snapshots, metrics history, aliases
internal/agent/     Agent logic — heartbeat, sysinfo, geo, device, compliance, shell, service, update
internal/tui/       Bubbletea TUI — dashboard, detail, hacking animation, splash, screensaver, styles
```

## Requirements

- Go 1.25+
- `cloudflared` for tunneling (optional for local testing)
