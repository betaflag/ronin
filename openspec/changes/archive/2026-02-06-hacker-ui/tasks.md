## 1. Theme & styles foundation

- [x] 1.1 Add `DoubleBorder` panel style, panel title style, and color-threshold metric styles (green/yellow/red) to `internal/tui/styles.go`
- [x] 1.2 Add ASCII art RONIN banner as a string constant in `internal/tui/styles.go`

## 2. Activity log (server-side)

- [x] 2.1 Create `EventLog` type in `internal/server/eventlog.go` — ring buffer (capacity 100) of `Event{Timestamp, Type, AgentID, Detail}` with `Add()` and `Recent(n)` methods
- [x] 2.2 Add `Events chan []Event` channel to `Server` struct and wire `notifyEvents()` helper (non-blocking send pattern)
- [x] 2.3 Emit connect/disconnect/heartbeat events from `handleWS()` and `handleHeartbeat()` in `internal/server/server.go`

## 3. TUI model updates

- [x] 3.1 Add `clockTime time.Time`, `events []server.Event`, and `viewSplash` state to TUI Model in `internal/tui/app.go`
- [x] 3.2 Add `Events <-chan []server.Event` to `NewModel()` params and wire event polling (same pattern as agent updates)
- [x] 3.3 Update tick handler to store `time.Now()` in `clockTime`
- [x] 3.4 Add splash screen view state: start in `viewSplash`, auto-transition to dashboard after 2s, any key skips

## 4. Dashboard overhaul

- [x] 4.1 Create `renderBanner()` helper that returns the ASCII banner (or plain "RONIN" if width < 80)
- [x] 4.2 Create `renderHeaderPanel()` — banner + status counts + live clock, wrapped in double-border panel
- [x] 4.3 Create `miniBar(pct float64)` helper — 5-char `▓░` bar with color thresholds
- [x] 4.4 Update `formatRow()` to use `miniBar()` for CPU/MEM/DISK columns instead of percentage text
- [x] 4.5 Create `renderFleetPanel()` — table header + rows wrapped in double-border "FLEET" panel
- [x] 4.6 Create `renderLogPanel()` — recent events formatted as log lines, wrapped in double-border "LOG" panel
- [x] 4.7 Rewrite `renderDashboard()` to compose header + fleet + log panels with `lipgloss.JoinVertical()`, with flat fallback for width < 60

## 5. Splash screen

- [x] 5.1 Create `renderSplash()` in `internal/tui/splash.go` — centered banner + "v0.1.0" + "SYSTEM ONLINE" in neon green

## 6. Detail view overhaul

- [x] 6.1 Update `renderDetail()` to wrap agent info section in a double-border panel titled with hostname + clock
- [x] 6.2 Wrap resource metrics section in a double-border "RESOURCES" panel
- [x] 6.3 Compose info + resources panels with `lipgloss.JoinVertical()`, with flat fallback for width < 60

## 7. Wire it all together

- [x] 7.1 Update `cmd/ronin/main.go` to pass the Events channel from Server to TUI Model
- [x] 7.2 Build and verify: dashboard shows bordered panels, banner, clock, mini bars, and scrolling log
- [x] 7.3 Verify: detail view shows bordered panels
- [x] 7.4 Verify: splash screen shows on startup and skips on keypress
