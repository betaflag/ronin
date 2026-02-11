## 1. Styles & character set

- [x] 1.1 Add 4 trail gradient styles (`TrailHead`, `TrailBright`, `TrailMid`, `TrailDim`) to `internal/tui/styles.go`
- [x] 1.2 Add `matrixChars` character set constant (half-width katakana U+FF66–U+FF9D + digits 0-9) in `internal/tui/screensaver.go`

## 2. Rain column model

- [x] 2.1 Define `RainColumn` struct in `internal/tui/screensaver.go` with fields: head, speed, trail length, char buffer, active flag, respawn delay counter
- [x] 2.2 Implement `initRainColumns(width, height int)` — creates column slice with randomized starting positions, speeds (1-3), and trail lengths (8-20)
- [x] 2.3 Implement `advanceRain(columns []RainColumn, height int)` — advances head positions, handles respawn, mutates trail characters (~10% per tick)

## 3. Screensaver rendering

- [x] 3.1 Implement `renderScreensaver(columns []RainColumn, width, height int)` — builds full-screen string with per-character gradient coloring (head=white, bright=green, mid=medium green, dim=dark green)

## 4. TUI model integration

- [x] 4.1 Add `viewScreensaver` to `viewState` enum, add `idleTicks int`, `rainColumns []RainColumn`, `prevView viewState` fields to Model in `internal/tui/app.go`
- [x] 4.2 Add `animTickMsg` type and `animTickCmd()` function returning an 80ms tick
- [x] 4.3 Wire idle counter: increment `idleTicks` on each `tickMsg`, reset to 0 on any `tea.KeyMsg` (except when in screensaver)
- [x] 4.4 Wire idle timeout: when `idleTicks >= 120` in tick handler, save current view to `prevView`, initialize rain columns, transition to `viewScreensaver`, start anim tick
- [x] 4.5 Wire manual toggle: `m` key in dashboard and detail views saves `prevView`, initializes rain columns, transitions to `viewScreensaver`, starts anim tick
- [x] 4.6 Wire screensaver dismiss: any keypress in `viewScreensaver` restores `prevView`, resets `idleTicks` to 0 (anim tick stops naturally since no new anim tick is issued)
- [x] 4.7 Wire `animTickMsg` handler: call `advanceRain()`, return next `animTickCmd()` only if still in `viewScreensaver`
- [x] 4.8 Add `viewScreensaver` case to `View()` calling `renderScreensaver()`

## 5. Footer update

- [x] 5.1 Update dashboard footer to include `[m] Matrix` keybind hint

## 6. Build & verify

- [x] 6.1 Build and verify: `m` key activates screensaver from dashboard, any key returns
- [x] 6.2 Verify: `m` key activates screensaver from detail view, any key returns to detail
- [x] 6.3 Verify: idle timeout triggers screensaver after 120s of no input
- [x] 6.4 Verify: rain animation renders with color gradient and character mutation
