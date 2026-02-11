## Context

Agents currently generate a random ID (`hostname-XXXX`) on every process start. Within a single process, the ID is stable and reconnections reuse it. But if the agent process restarts (crash, reboot, update), a fresh ID is generated and the old entry lingers as an offline ghost in the registry. The registry also destroys metrics history (ring buffers) when an agent reconnects, since `Register()` creates a brand-new `AgentInfo`.

## Goals / Non-Goals

**Goals:**
- Agents keep the same identity across process restarts
- Reconnecting agents preserve their metrics history in the server registry
- Stale offline entries are automatically cleaned up
- Users can manually dismiss offline agents from the dashboard

**Non-Goals:**
- Persistent storage for agent registry (stays in-memory)
- WebSocket ping/pong health checks (current 90s stale detection is sufficient)
- Distinguishing graceful shutdown vs crash on the server side

## Decisions

### 1. File-persisted agent ID

**Decision**: Write the agent ID to `~/.ronin-agent-id` on first run; read it back on subsequent runs.

**Alternatives considered**:
- *Machine fingerprint (hostname + MAC hash)*: MAC addresses can change on VM clones; less reliable.
- *Hostname only*: Not unique enough — laptop names like "MacBook-Pro" are common.

**Rationale**: A file is simple, explicit, and survives reboots. If the file is lost, a new ID is generated — acceptable behavior (the agent just appears as a new device). The ID format stays `<hostname>-<4hex>` for readability.

**ID file path**: Use `$HOME/.ronin-agent-id`. If `$HOME` is unset or the file can't be read/written, fall back to generating a new random ID (no crash).

### 2. Reconnect-aware registry

**Decision**: `Register()` checks if an entry already exists for the agent ID. If so, it updates the connection and sets status to "online" but preserves hostname, metrics, and ring buffers. If not, it creates a fresh entry as before.

**Rationale**: This is a one-line `if` check. The first heartbeat after reconnection will update all fields anyway, so we only need to preserve the history ring buffers and avoid resetting them.

### 3. Auto-purge stale offline entries

**Decision**: Extend `MarkOfflineIfStale()` to also delete entries that have been offline for more than 1 hour. This reuses the existing 10-second ticker — no new goroutine.

**Rationale**: 1 hour is generous enough that a rebooting machine won't be purged, but short enough to keep the dashboard clean. With stable IDs, a rebooting agent will reclaim its entry before the purge window.

### 4. Manual dismiss from TUI

**Decision**: `d` key on the dashboard removes the selected agent if it's offline. Online agents cannot be dismissed. The server's `Registry` gets a `Delete()` method that fully removes the map entry.

**Rationale**: Auto-purge handles the common case, but users may want to immediately remove a decommissioned machine. The `d` key matches the vim-inspired keybinding style already in use.

## Risks / Trade-offs

- **[Risk] Agent ID file lost** → Agent gets a new ID, appears as a new device. Old entry auto-purges after 1h. Acceptable for a ~50 device fleet.
- **[Risk] Two agents with same ID file** (e.g., cloned VM) → They'll fight over the same registry entry. Mitigation: this is an edge case; the fix is to delete the ID file on one clone.
- **[Trade-off] 1h auto-purge window** → Could be too short for machines that are off on weekends. For now, 1h is fine; can be made configurable later if needed.
