## 1. Trail color styles

- [x] 1.1 Add amber trail gradient styles (head, bright, mid, dim) to `styles.go`
- [x] 1.2 Add red trail gradient styles (head, bright, mid, dim) to `styles.go`
- [x] 1.3 Add grey trail gradient styles (head, bright, mid, dim) to `styles.go`

## 2. Rain column model

- [x] 2.1 Add `colorTier` field (green/amber/red/grey) to `RainColumn` struct
- [x] 2.2 Add agent health → color tier mapping function that takes an `AgentInfo` and returns a color tier
- [x] 2.3 Add name surfacing state to `RainColumn`: name rune slice, current name position, and a flag indicating name mode
- [x] 2.4 Update `initRainColumns` to accept `[]server.AgentInfo` and assign initial color tiers by random agent sampling

## 3. Color-aware rendering

- [x] 3.1 Update `renderScreensaver` to accept `[]server.AgentInfo` parameter
- [x] 3.2 Update `renderScreensaver` to select trail gradient based on column's `colorTier` instead of hardcoded green
- [x] 3.3 Update `advanceRain` to accept `[]server.AgentInfo` and re-sample agent color tier when a column respawns

## 4. Name surfacing mechanic

- [x] 4.1 Add a name queue (agent index + tick counter) to track cycling through agents
- [x] 4.2 Inject next agent name into a random column every ~37 ticks (~3 seconds) — set column to name mode at speed 1
- [x] 4.3 Render name characters instead of katakana when a column is in name mode, using the agent's color tier
- [x] 4.4 Resume normal katakana rain after the name has fully scrolled through

## 5. Plumbing

- [x] 5.1 Update `app.go` to pass `m.agents` to `renderScreensaver` and `initRainColumns`
- [x] 5.2 Update `advanceRain` call in `app.go` to pass agents
- [x] 5.3 Build and verify all targets compile
