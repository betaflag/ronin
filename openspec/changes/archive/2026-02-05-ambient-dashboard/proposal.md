## Why

The matrix screensaver is pure decoration — random katakana with no connection to the live fleet. It could instead serve as an ambient monitor that communicates fleet health through color and motion, readable at a glance from across the room.

## What Changes

- Rain column colors reflect fleet health: green (healthy), amber (CPU > 70%), red (CPU > 90% or compliance alert), grey (offline)
- Agent names periodically surface as falling text within the rain, cycling through the fleet
- Overall rain density and color distribution mirrors aggregate fleet status
- The screensaver renderer receives live agent data from the model

## Capabilities

### New Capabilities
- `ambient-rain`: Fleet-aware matrix rain that maps agent health to column colors and surfaces agent names as falling text

### Modified Capabilities
- `matrix-screensaver`: The screensaver now requires agent data and renders fleet-aware colors instead of uniform green

## Impact

- `internal/tui/screensaver.go` — Major rework: color selection per column based on agent health, name surfacing mechanic
- `internal/tui/app.go` — Pass agents to screensaver renderer
- `internal/tui/styles.go` — May need amber/red/grey trail color styles
