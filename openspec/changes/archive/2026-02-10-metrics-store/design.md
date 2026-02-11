## Context

Ronin keeps all agent state in an in-memory registry. Metrics history is a fixed-size ring buffer (60 samples ≈ 30 minutes). When the TUI process exits, all state is lost — agents appear fresh on next start, offline devices disappear entirely. The only persisted data today is agent aliases (`~/.ronin/aliases.json`).

The fleet is ~50 devices, heartbeats arrive every 30 seconds. The server runs on a single host machine exposed via Cloudflare Tunnel.

## Goals / Non-Goals

**Goals:**
- Agent state and metrics survive TUI restarts.
- Offline devices retain their last-known full snapshot (viewable in the TUI).
- Sparkline ring buffers are pre-populated from historical data on startup.
- Minimal footprint — single file, no external services, no schema migrations tooling.
- Zero impact on cross-compilation (no CGo).

**Non-Goals:**
- Trend analysis dashboards or advanced querying (just sparklines and last-known state).
- Storing events (connects, disconnects, update pushes) — only heartbeat data.
- Exposing metrics via an API or exporting them.
- Changing the agent binary or protocol in any way.

## Decisions

### 1. SQLite via `modernc.org/sqlite` (pure Go)

**Choice**: `modernc.org/sqlite` — a CGo-free SQLite implementation transpiled from C to Go.

**Alternatives considered**:
- `mattn/go-sqlite3`: Battle-tested but requires CGo. Cross-compiling for darwin/arm64, darwin/amd64, and windows/amd64 would need C cross-compilers in the build environment. Rejected for build complexity.
- `etcd-io/bbolt`: Pure Go, tiny binary impact (~0.5 MB). But it's a key/value store — time-range queries for metric history would require manual prefix iteration. Rejected because SQL fits the query patterns (time ranges, per-agent lookups) much more naturally.

**Trade-off**: `modernc.org/sqlite` adds ~8-10 MB to the `ronin` binary. Acceptable given the TUI is not size-constrained (only runs on the operator's machine).

### 2. Two-table schema

**`agent_snapshots`** — One row per agent, upserted on every heartbeat. Stores the full `HeartbeatPayload` as a JSON blob. Primary key is `agent_id`. This is the "last-known state" table.

**`metrics`** — Append-only time-series. One row per heartbeat, storing only `agent_id`, `timestamp`, `cpu`, `mem`, `disk`. Indexed on `(agent_id, ts)`.

**Rationale**: Separating snapshots from metrics keeps the time-series table lean (5 columns, ~40 bytes/row) while the snapshot table captures the full heartbeat payload without needing 20+ columns. JSON blob for snapshots avoids schema churn when `HeartbeatPayload` gains fields.

### 3. New `internal/store` package

The store is a standalone package exposing a small interface:
- `Open(path) → Store` — opens or creates the DB file, ensures tables exist.
- `SaveHeartbeat(agentID, HeartbeatPayload)` — upserts snapshot + appends metric row.
- `DeleteAgent(agentID)` — removes snapshot and metrics for a purged/dismissed agent.
- `LoadAgents() → []AgentSnapshot` — returns all snapshots (startup).
- `LoadMetrics(agentID, since) → []MetricRow` — returns metric history for ring buffer fill.
- `Prune(olderThan)` — deletes metrics older than the retention window.
- `Close()` — closes the DB.

The server creates the store and calls into it. The store has no knowledge of the registry, TUI, or WebSocket layer.

### 4. Synchronous writes in the heartbeat path

At 50 agents × 1 heartbeat/30s ≈ 1.7 writes/sec, SQLite handles this trivially. No need for write batching, WAL mode, or a background writer. A simple `INSERT` + `UPSERT` in the heartbeat handler is sufficient.

WAL mode is enabled for better read/write concurrency (startup reads while heartbeats may arrive), but this is a minor optimization, not a necessity.

### 5. DB location: `~/.ronin/ronin.db`

Sits alongside `aliases.json` in the existing Ronin config directory. The directory is already created by `AliasStore`. No new filesystem conventions needed.

### 6. 7-day metric retention with startup pruning

Metrics older than 7 days are deleted on startup via `Prune()`. No background ticker needed — the DB is only written by one process, and pruning once per session is sufficient. At worst case (50 agents, 30s intervals, 7 days), the metrics table holds ~1M rows ≈ 40 MB.

### 7. Startup: load then merge

On startup, the store loads all agent snapshots and recent metrics. The server pre-populates the registry from snapshots (status set to "offline" — they'll flip to "online" when agents reconnect). Ring buffers are filled from the metrics table (last 60 samples per agent). Once live heartbeats arrive, they overwrite stale data naturally.

## Risks / Trade-offs

- **Binary size increase (~8-10 MB)** → Acceptable for the server binary. Agent binary is unaffected.
- **First-run schema creation could fail (permissions, disk full)** → Log error and continue without persistence. The system degrades gracefully to the current in-memory-only behavior.
- **DB corruption (power loss, crash)** → SQLite with WAL mode is crash-safe. Worst case, the DB is deleted and rebuilt from live heartbeats.
- **JSON blob in snapshots couples to HeartbeatPayload serialization** → If field names change, old snapshots may have stale keys. Acceptable — snapshots are overwritten on next heartbeat, so stale data is transient.
