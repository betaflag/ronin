## Why

The TUI already has a hacker aesthetic with neon green/cyan borders, ASCII banner, and activity log. A Matrix-style digital rain screensaver completes the experience — the terminal rains green characters when idle, and snaps back to the dashboard on any keypress. It also serves a practical purpose: visual confirmation that the TUI process is alive during long monitoring sessions.

## What Changes

- Add a Matrix digital rain animation view (falling columns of katakana, digits, and symbols with color gradient from white head to fading green trail)
- Add idle timeout detection (120s of no keypresses) that triggers the screensaver
- Add manual toggle keybind (`m`) to activate/deactivate the screensaver from dashboard or detail views
- Add a fast animation tick (~80ms) that only runs while the screensaver is active
- Any keypress during screensaver returns to the previous view (dashboard or detail)

## Capabilities

### New Capabilities
- `matrix-screensaver`: Matrix digital rain animation view with idle timeout activation, manual toggle, column-based rain rendering with color gradients, and character mutation

### Modified Capabilities
- `tui-dashboard`: Add `m` keybind for screensaver toggle, idle timer reset on keypresses

## Impact

- `internal/tui/` — New screensaver view file, model state additions (idle timer, screensaver column state, previous view tracking), new animation tick command
- `internal/tui/app.go` — New view state, idle counter, key handling for toggle and dismiss
- `internal/tui/styles.go` — May need additional green gradient colors for trail fade effect
