## Why

The dashboard header panel wastes its right half — the ASCII banner sits left while the rest is empty space. For a hacker-aesthetic TUI, the header should feel like a war room status display with dense, labeled readouts alongside the banner.

## What Changes

- Redesign the header panel to place status readouts right-aligned next to the ASCII banner
- Add labeled readout lines: NODES (online/offline counts), UPLINK (server address), TIME (live clock)
- Show version in the header readouts
- Use dim label styling for readout labels, bright values for data

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `tui-dashboard`: Header panel layout changes from banner-over-status to side-by-side banner + readouts

## Impact

- `internal/tui/dashboard.go` — `renderHeaderPanel` function rewritten
- `internal/tui/styles.go` — may need a dim label style for readout labels
- `internal/server/server.go` — server address needs to be accessible to TUI (already available via `Server.Addr`)
- `cmd/ronin/main.go` — version string needs to reach TUI model
