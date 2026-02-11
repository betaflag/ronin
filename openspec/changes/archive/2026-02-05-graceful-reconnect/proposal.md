## Why

Agents regenerate their ID on every process restart, creating duplicate "offline" ghost entries in the registry. Reconnections also wipe metrics history (ring buffers reset). For a fleet tool, stable identity and seamless reconnection are table-stakes.

## What Changes

- Agent persists its ID to disk on first run and reuses it across restarts
- Server registry preserves existing agent state (metrics history, metadata) when an agent reconnects with a known ID
- Stale offline agents are auto-purged from the registry after a configurable timeout
- Dashboard gains a dismiss keybind to manually remove offline agents

## Capabilities

### New Capabilities
- `agent-identity`: Stable, file-persisted agent identity that survives process restarts

### Modified Capabilities
- `agent-core`: Agent reads/writes persistent ID file instead of generating a random ID each time
- `server`: Registry preserves history on reconnect; auto-purges stale offline entries
- `tui-dashboard`: Add dismiss keybind (`d`) to remove offline agents from the list

## Impact

- `internal/agent/agent.go` — ID generation replaced with file-based persistence
- `internal/server/registry.go` — `Register()` gains reconnect-aware logic; new `Purge()` method
- `internal/tui/dashboard.go` — new `d` keybind for dismiss
- `internal/tui/app.go` — handle dismiss key, wire to registry
- No protocol changes, no new dependencies
