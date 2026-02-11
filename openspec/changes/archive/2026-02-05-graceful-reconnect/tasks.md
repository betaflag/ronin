## 1. Agent Identity

- [x] 1.1 Create `internal/agent/identity.go` — `LoadOrCreateID()` function that reads `$HOME/.ronin-agent-id`, or generates + writes a new ID if the file doesn't exist. Falls back to random ID if file operations fail.
- [x] 1.2 Update `agent.New()` in `internal/agent/agent.go` to call `LoadOrCreateID()` instead of `generateID()`

## 2. Registry Reconnect

- [x] 2.1 Update `Registry.Register()` in `internal/server/registry.go` — if an agent ID already exists, preserve ring buffers and metadata, update conn + status to "online" instead of creating a new entry
- [x] 2.2 Add `Registry.Delete(id)` method — fully removes an entry from the map, but only if the agent is offline

## 3. Auto-Purge

- [x] 3.1 Extend `Registry.MarkOfflineIfStale()` to also delete entries that have been offline for more than 1 hour (last seen > 1h ago and status == "offline")

## 4. TUI Dismiss

- [x] 4.1 Add `d` keybind in `internal/tui/app.go` — on dashboard, dismiss the selected agent if offline (call server registry's `Delete`)
- [x] 4.2 Wire dismiss: pass server `*Registry` (or a dismiss callback) into TUI `Model` so it can call `Delete`
- [x] 4.3 Update footer in `internal/tui/dashboard.go` to include `[d] Dismiss`

## 5. Verify

- [x] 5.1 Build both binaries and confirm no compilation errors
