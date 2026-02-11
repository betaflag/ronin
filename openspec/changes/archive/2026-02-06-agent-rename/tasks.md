## 1. Alias store

- [x] 1.1 Create `AliasStore` type in `internal/server/aliases.go` with `sync.Mutex`, `path string`, and `aliases map[string]string` fields
- [x] 1.2 Implement `NewAliasStore(path string)` constructor that calls `Load()`
- [x] 1.3 Implement `Load()` — reads JSON file, handles missing file (empty map) and corrupted JSON (log warning, empty map)
- [x] 1.4 Implement `Save()` — creates `~/.ronin/` dir if needed, writes JSON with indentation
- [x] 1.5 Implement `Get(id string) string`, `Set(id, name string)`, `Delete(id string)` — Set and Delete call Save()

## 2. Registry integration

- [x] 2.1 Add `Alias string` field to `AgentInfo` in `internal/server/registry.go`
- [x] 2.2 Add `Aliases *AliasStore` field to `Registry` struct
- [x] 2.3 Update `Register()` and `Update()` to populate `AgentInfo.Alias` from the alias store
- [x] 2.4 Add `Rename(id, name string)` method to `Registry` — calls `Aliases.Set()` (or `Delete()` if empty), updates AgentInfo.Alias, triggers notify

## 3. Server wiring

- [x] 3.1 Initialize `AliasStore` in `server.New()` with path `~/.ronin/aliases.json`
- [x] 3.2 Pass `AliasStore` to `Registry` on creation
- [x] 3.3 Add `rename` callback in `cmd/ronin/main.go` that calls `srv.Registry.Rename()`, pass to TUI Model

## 4. Display name helper

- [x] 4.1 Add `displayName(agent AgentInfo) string` helper in `internal/tui/dashboard.go` — returns Alias if non-empty, otherwise Hostname
- [x] 4.2 Update `formatRow()` and `formatRowCompact()` to use `displayName()` for the HOST column
- [x] 4.3 Update sort in `renderFleetPanel()` and `renderDashboardFlat()` to sort by display name
- [x] 4.4 Update `renderDetail()` panel title to use display name, keep hostname in info section

## 5. Rename TUI interaction

- [x] 5.1 Add `renaming bool` and `renameInput textinput.Model` fields to TUI Model, add `renameAgentID string` to track which agent is being renamed
- [x] 5.2 Add `rename func(id, name string)` callback to `NewModel()` params and wire from main.go
- [x] 5.3 Handle `r` key in dashboard: initialize textinput with current display name, set `renaming = true`
- [x] 5.4 Handle key input during rename mode: forward to textinput, Enter confirms (call rename callback), Esc cancels
- [x] 5.5 Render rename footer: when `renaming`, render `"Rename: " + textinput.View()` + `"  [Enter] OK  [Esc] Cancel"` instead of normal footer
- [x] 5.6 Update dashboard footer to include `[r] Rename` keybind hint

## 6. Build & verify

- [x] 6.1 Build and verify: `r` key opens rename input, Enter saves, Esc cancels
- [x] 6.2 Verify: alias persists in `~/.ronin/aliases.json` and survives server restart
- [x] 6.3 Verify: display name shows alias in dashboard and detail view title
- [x] 6.4 Verify: clearing alias restores hostname display
