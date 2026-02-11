## Why

Agents display their raw OS hostname (e.g., "Mac.localdomain") in the dashboard and detail views. Hostnames are often ugly, duplicated, or meaningless. Users need to assign friendly display names (e.g., "Nicolas MacBook", "Office Server") to quickly identify agents in a fleet. This is the first server-side persistence feature.

## What Changes

- Add server-side alias store: a JSON file (`~/.ronin/aliases.json`) mapping agent IDs to display names
- Add rename interaction in the TUI: press `r` on a selected agent to enter a text input in the footer bar, press Enter to confirm or Esc to cancel
- Display the alias (if set) instead of the hostname throughout the dashboard and detail views, with the hostname still shown in the detail view's info section
- Load aliases on startup, save on change

## Capabilities

### New Capabilities
- `agent-alias`: Server-side alias store (load/save JSON file) and alias resolution for display names

### Modified Capabilities
- `tui-dashboard`: Add `r` rename keybind, footer text input mode, display alias instead of hostname
- `agent-detail-view`: Display alias as panel title (with hostname still shown in info section)

## Impact

- `internal/server/` — New `aliases.go` file for alias store (load/save `~/.ronin/aliases.json`)
- `internal/server/registry.go` — AgentInfo gains `Alias` field, registry integrates alias lookup
- `internal/tui/app.go` — New input mode for rename, `r` keybind in dashboard
- `internal/tui/dashboard.go` — Display alias in HOST column when set
- `internal/tui/detail.go` — Display alias as panel title, hostname in info section
- New directory `~/.ronin/` created on first rename
