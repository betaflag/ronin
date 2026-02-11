## Why

The dashboard shows a one-line summary per agent. When investigating a specific device — diagnosing a CPU spike, checking memory trends, confirming disk usage — the operator needs a dedicated detail view with richer metrics and history. Without historical sparklines, the operator only sees the current instant and can't tell if a spike is a blip or a trend.

## What Changes

- Add per-agent metrics history (ring buffer of last 60 samples ≈ 30 minutes at 30s heartbeat interval) to the server registry
- Add an agent detail TUI view showing full agent info, resource progress bars with current values, and sparkline graphs for CPU, MEM, and DISK over the last 30 minutes
- Add view routing: `Enter` on dashboard opens detail for selected agent, `Esc` returns to dashboard
- Format uptime as human-readable (e.g., "4d 12h")

## Capabilities

### New Capabilities
- `metrics-history`: Server-side per-agent ring buffer that accumulates CPU, MEM, and DISK samples from heartbeats
- `agent-detail-view`: TUI detail screen with agent info, resource bars, sparkline graphs, and view navigation

### Modified Capabilities
- `tui-dashboard`: Adding `Enter` key binding to navigate to detail view for the selected agent

## Impact

- **Modified code**: `internal/server/registry.go` (add history storage), `internal/tui/app.go` (view routing and state)
- **New code**: `internal/tui/detail.go` (detail view rendering)
- **No new dependencies**: Sparklines rendered with Unicode block characters, no external library needed
- **No protocol changes**: Uses existing heartbeat data
- **No agent changes**: Server-side only
