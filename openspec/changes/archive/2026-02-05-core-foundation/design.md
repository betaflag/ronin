## Context

Ronin is a greenfield Go project — no code exists yet. The project.md defines the full vision: a lightweight RMM with two binaries (`ronin` TUI + `ronin-agent`), communicating over WebSocket through a Cloudflare Tunnel. This design covers the core foundation: protocol, server, agent, and dashboard — the minimum needed for agents to connect and appear in a fleet view.

## Goals / Non-Goals

**Goals:**
- Establish the message protocol and envelope format used by all future features
- Build a WebSocket server with an in-memory agent registry
- Build an agent that connects, sends heartbeats with system metrics, and auto-reconnects
- Build a TUI shell with theme and fleet dashboard showing live agent status
- Wire both binaries so the system works end-to-end locally

**Non-Goals:**
- Remote shell, file browser, software inventory, alerts (future changes)
- Authentication/authorization (acceptable for v1 with trusted ~50 device fleet)
- Persistent storage (in-memory registry is sufficient)
- Agent auto-update mechanism
- Multi-operator support

## Decisions

### 1. Message envelope uses `encoding/json` with typed payload

The envelope carries `type`, `id`, `agent_id`, `timestamp`, and a `json.RawMessage` payload. This lets the server route by type without deserializing the payload, and each handler unmarshals into the specific payload struct.

**Alternative considered:** Protobuf — adds complexity and a build step for ~50 agents. JSON is human-readable and debuggable, overhead is negligible at this scale.

### 2. Agent ID is `hostname-xxxx` generated once and held in memory

The agent generates its ID at startup as `<hostname>-<4 random hex chars>`. It's not persisted to disk — a restart generates a new ID. The server treats each connection as a new agent.

**Alternative considered:** Persist agent ID to a file so restarts are recognized. Deferred — adds file I/O complexity and for ~50 devices the operator can easily correlate. Can be added later without protocol changes.

### 3. Server uses gorilla/websocket with one goroutine per connection

Each agent connection gets a read-pump goroutine. The server's agent registry is a `sync.RWMutex`-protected map. Writes happen on connect/disconnect/heartbeat; reads happen on TUI refresh.

**Alternative considered:** Channel-based registry with a single manager goroutine. Simpler mental model but adds indirection. Mutex map is idiomatic Go for this scale.

### 4. TUI communicates with server via Go channels, not WebSocket

The TUI and server run in the same process. The server sends agent updates to the TUI through a channel of `AgentInfo` snapshots. No need for the TUI to be a WebSocket client to its own server.

**Alternative considered:** Have the TUI connect as a WebSocket client. Would decouple them but adds unnecessary complexity when they share a process.

### 5. Agent offline detection: 3x heartbeat interval

An agent is marked "offline" if no heartbeat is received within 90 seconds (3 × 30s interval). This tolerates occasional network hiccups without false positives.

### 6. TUI polls agent state on a ticker, not push

The dashboard refreshes on a 1-second ticker, reading the latest agent registry snapshot. This decouples TUI rendering from WebSocket message frequency and keeps the bubbletea model simple (tick → read state → render).

## Risks / Trade-offs

- **No auth on WebSocket** → Any client knowing the tunnel URL can connect as an agent. Acceptable for v1 with a private tunnel URL. Mitigation: add a shared-secret header check in a future change.
- **In-memory registry** → All agent state lost on `ronin` restart. Mitigation: agents reconnect automatically, fleet rebuilds within one heartbeat interval (30s).
- **Non-persistent agent ID** → Agent restarts create "new" agents in the registry. Mitigation: stale entries age out (offline for >5 min can be pruned). Acceptable at ~50 devices.
- **Single-process TUI + server** → If the TUI crashes, the server goes down too. Mitigation: at this scale, the operator just restarts. Separation can come later if needed.
