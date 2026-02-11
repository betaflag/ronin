## 1. Metrics History

- [x] 1.1 Add `RingBuffer` struct to `internal/server/registry.go` — fixed `[60]float64` array with `count int`, methods: `Add(float64)`, `Values() []float64` (oldest to newest)
- [x] 1.2 Add `CPUHist`, `MemHist`, `DiskHist` ring buffers to `AgentInfo` and append values in `Registry.Update()`

## 2. Detail View

- [x] 2.1 Add sparkline rendering function to `internal/tui/detail.go` — maps `[]float64` (0-100 range) to string of Unicode block characters (▁▂▃▄▅▆▇█)
- [x] 2.2 Add progress bar rendering function — maps percentage to filled/empty bar string (█░) with value label
- [x] 2.3 Add uptime formatting helper — converts seconds to human-readable string (e.g., "4d 12h", "2h 35m", "45m")
- [x] 2.4 Implement `renderDetail(agent AgentInfo, width int) string` — agent info header, resource bars with sparklines, footer with key hints

## 3. View Routing

- [x] 3.1 Add view state to `Model` in `internal/tui/app.go` — `view` enum (`viewDashboard`/`viewDetail`), `selectedAgentID string`
- [x] 3.2 Wire `Enter` key on dashboard to switch to detail view (set view state + capture selected agent ID)
- [x] 3.3 Wire `Esc` key in detail view to return to dashboard, `q` to quit from both views
- [x] 3.4 Update `View()` to dispatch rendering based on current view state, finding agent by ID from latest snapshot

## 4. Verify

- [x] 4.1 Build and test: start `ronin`, connect agent, verify dashboard Enter opens detail, sparklines grow over time, Esc returns to dashboard
