## Why

All agent state and metrics are in-memory only. When the TUI restarts, every agent appears as new with empty sparklines, and offline agents vanish entirely. For a fleet of ~50 devices, operators need metrics to survive restarts and need to inspect the last-known state of offline devices.

## What Changes

- Add an embedded SQLite database (`~/.ronin/ronin.db`) using `modernc.org/sqlite` (pure Go, no CGo — preserves easy cross-compilation).
- Persist the full heartbeat snapshot per agent (upserted on every heartbeat) so offline agents retain their last-known state across restarts.
- Persist lean time-series metrics (agent_id, timestamp, cpu, mem, disk) on every heartbeat for historical sparklines.
- On TUI startup, pre-populate the agent registry and ring buffers from the database.
- Auto-prune metrics older than 7 days to keep the DB small (~200 MB worst case).

## Capabilities

### New Capabilities
- `metrics-store`: SQLite-backed persistence layer — opening/closing the DB, saving heartbeat snapshots and lean metrics, loading agents and metric history on startup, and pruning old data.

### Modified Capabilities
- `server`: The server startup sequence loads persisted agents and metrics from the store. The heartbeat handler writes to the store alongside the in-memory registry. Shutdown closes the store. The auto-purge of agents offline >1h also deletes them from the store.
- `metrics-history`: Ring buffers are pre-populated from stored metrics on startup instead of always starting empty.

## Impact

- **New dependency**: `modernc.org/sqlite` (pure Go, adds ~8-10 MB to `ronin` binary; agent binary unaffected).
- **New package**: `internal/store/` — DB open/close, read/write operations.
- **Modified**: `internal/server/` — integrates store calls into heartbeat handling, startup, shutdown, and purge.
- **Modified**: `internal/server/registry.go` — ring buffer population on startup.
- **Modified**: `cmd/ronin/main.go` — opens the store and passes it to the server.
- **New file on disk**: `~/.ronin/ronin.db` created on first run.
- **Agent binary**: No changes. The agent protocol is unchanged.
