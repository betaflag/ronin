## Context

The matrix screensaver (`internal/tui/screensaver.go`) renders falling katakana rain with uniform green coloring and no connection to live fleet data. The screensaver is driven by `animTickMsg` at 80ms and receives only `[]RainColumn, width, height`. The `Model` holds `[]server.AgentInfo` with live CPU, compliance, and status data that updates every heartbeat (~30s).

## Goals / Non-Goals

**Goals:**
- Make the rain visually reflect fleet health through color (green/amber/red/grey)
- Surface agent names periodically as falling text within the rain
- Keep the screensaver ambient — glanceable, not demanding attention
- Zero impact on agent or server code — TUI-only change

**Non-Goals:**
- Per-agent column bands (doesn't scale to 50 agents on a 120-col terminal)
- Interactive controls while in screensaver mode (any key still dismisses)
- Replacing the rain effect with a different visualization

## Decisions

### 1. Statistical color distribution (not per-agent mapping)

Each rain column, on spawn, randomly samples an agent from the current fleet. The column inherits that agent's health state as its color. Over time, the statistical distribution of column colors mirrors fleet health: if 10% of agents are hot, ~10% of columns run amber/red.

**Why not per-agent bands**: At 50 agents on 120 columns, each band would be 2-3 chars wide — too narrow for any visual effect. The statistical approach scales to any fleet size without layout changes.

### 2. Agent names fall as rain drops

A name queue cycles through all agents. Every ~3 seconds, the next agent name is injected into a random column. The name falls vertically with the same physics as katakana — same speed, same trail fade. The head character of the name is bright (white for online, grey for offline, amber/red for alerting). After the name passes, the column resumes normal katakana.

**Why vertical text**: Horizontal overlays would break the rain aesthetic. Vertical falling text IS rain — it just happens to be readable.

### 3. Pass agents slice to renderer

`renderScreensaver` gains a `[]server.AgentInfo` parameter. The `initRainColumns` function takes agents to seed initial color assignments. On each `advanceRain` tick, agent state is used to update respawning columns. This is the minimal plumbing change.

### 4. New trail color styles

Add amber, red, and grey variants of the existing 4-tier trail gradient (head, bright, mid, dim). Each column carries a `colorTier` enum that selects which gradient to use. The existing green gradient remains the default.

## Risks / Trade-offs

- **Performance**: Passing `[]AgentInfo` to the renderer on every 80ms tick adds a slice copy. At 50 agents this is negligible (~few KB). → No mitigation needed.
- **Visual noise**: Too many colors could make the rain look chaotic rather than ambient. → Keep amber/red subtle; only CPU > 70% or compliance failures trigger non-green. Most of the time it should still be predominantly green.
- **Name readability**: Vertical text at speed 3 (fastest) may be hard to read. → Names always fall at speed 1 (slowest) regardless of column speed setting.
