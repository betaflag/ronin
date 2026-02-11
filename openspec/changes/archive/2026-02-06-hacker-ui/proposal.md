## Why

The TUI works but looks like a plain spreadsheet — flat text, no borders, no sense of activity. For a tool called "Ronin" with a hacker aesthetic, the UI should feel like a movie terminal: dense panels, box-drawing borders, visual activity, and ASCII art branding. This is a visual overhaul to match the tool's identity.

## What Changes

- Add box-drawing borders (double-line) around all views using lipgloss borders, creating distinct panels (header, fleet table, log, detail sections)
- Add ASCII art "RONIN" banner in the dashboard header
- Add live clock (HH:MM:SS) in the top-right corner, ticking every second
- Replace plain percentage text in the dashboard table with inline mini bar characters (▓░) with color thresholds (green < 50%, yellow 50-80%, red > 80%)
- Add an activity log panel at the bottom of the dashboard showing recent events (heartbeats, connects, disconnects, alerts) as a scrolling feed
- Add a startup splash screen shown briefly when the TUI launches
- Apply bordered panel layout to the detail view (header panel, resources panel)

## Capabilities

### New Capabilities
- `activity-log`: Server-side event log (ring buffer) capturing heartbeats, connections, disconnections, and alerts; exposed to TUI for rendering
- `startup-splash`: Brief splash screen shown on TUI launch before transitioning to dashboard

### Modified Capabilities
- `tui-dashboard`: Bordered panel layout, ASCII banner, live clock, mini bar charts in table, activity log panel at bottom
- `agent-detail-view`: Bordered panel layout with header and resources sections

## Impact

- `internal/tui/styles.go` — New border styles, panel styles, color threshold styles
- `internal/tui/dashboard.go` — Major rework: bordered layout, banner, clock, mini bars, log panel
- `internal/tui/detail.go` — Bordered panel layout
- `internal/tui/app.go` — Splash screen state, clock tick, activity log integration
- `internal/server/server.go` — Emit events to activity log
- `internal/server/` — New event log type (ring buffer of recent events)
- No new dependencies (lipgloss already supports borders)
