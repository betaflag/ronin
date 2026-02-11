## Context

The Ronin TUI already has a hacker aesthetic with neon green/cyan double-border panels, an ASCII banner, mini bar charts, and an activity log. The splash screen shows on startup for 2 seconds. The TUI uses bubbletea with a 1-second tick for clock updates and agent polling. A Matrix digital rain screensaver would complete the aesthetic and provide visual confirmation the process is alive during idle monitoring sessions.

## Goals / Non-Goals

**Goals:**
- Add a Matrix-style digital rain animation that activates on idle timeout or manual toggle
- Keep CPU usage minimal when screensaver is not active (no fast tick running)
- Seamless transition: any keypress returns to the previous view instantly
- Self-contained implementation that doesn't complicate existing view logic

**Non-Goals:**
- Configurable idle timeout (hardcode 120s, can be made configurable later)
- Sound effects or terminal bell
- Screensaver "modes" or variations (single rain effect only)
- Saving/restoring exact scroll position in fleet table (cursor position is preserved)

## Decisions

### 1. Column-based rain model

Each terminal column gets an independent `RainColumn` struct with its own head position, speed, trail length, and character buffer. Columns activate/deactivate randomly to create natural density variation (~40-60% active at any time).

**Why over full-screen random characters:** Column-based rain is what makes the Matrix effect recognizable. Random scatter would look like static noise.

### 2. Separate animation tick (~80ms) only during screensaver

A dedicated `animTickMsg` type with an 80ms interval, started when entering screensaver view and stopped when leaving. The existing 1s `tickMsg` continues running so the clock and agent data stay current in the background.

**Why over speeding up the main tick:** The main tick drives clock updates and agent polling. Running it at 80ms would waste CPU on 12x more agent channel reads for no benefit. A separate tick isolates the animation cost.

### 3. Idle counter on existing 1s tick

Increment an `idleTicks int` counter on each `tickMsg`. Reset to 0 on any `tea.KeyMsg`. When `idleTicks >= 120`, transition to screensaver. This avoids any new timer or goroutine.

**Why over a separate idle timer:** The 1-second granularity is fine for a 120-second timeout. Reusing the existing tick keeps the implementation simple with no additional concurrency.

### 4. Character set: half-width katakana + digits

Use Unicode half-width katakana (U+FF66–U+FF9D, 56 characters) mixed with ASCII digits 0-9. Characters in the trail randomly mutate every few ticks to create the signature Matrix "flickering" effect.

**Why half-width over full-width katakana:** Full-width characters are 2 cells wide and would halve the column density, making the rain look sparse. Half-width katakana are single-cell and match the original Matrix aesthetic.

### 5. Color gradient via 4 lipgloss styles

Define 4 styles for the trail gradient:
- Head: bright white (`#FFFFFF`)
- Bright trail (2-3 chars): neon green (`#39FF14`)
- Mid trail: medium green (`#00AA00`)
- Dim trail: dark green (`#005500`)

**Why 4 levels over smooth gradient:** Lipgloss applies styles per-string, not per-character with interpolation. 4 discrete levels provide a convincing fade effect with simple per-character style selection.

### 6. New file `internal/tui/screensaver.go`

All Matrix rain logic (state, rendering, column management) in a single new file. The model additions (viewState, idle counter, rain state) go in `app.go`. Style additions go in `styles.go`.

**Why a separate file:** Keeps the ~150-200 line rendering logic isolated. Same pattern as `splash.go`, `detail.go`, `dashboard.go`.

## Risks / Trade-offs

- **CPU usage during animation** → The 80ms tick only runs while in screensaver mode. Rendering is O(width × height) string building with no allocations beyond the frame buffer. Acceptable for a terminal app.
- **Terminal compatibility** → Half-width katakana requires UTF-8 terminal support. All modern terminals (iTerm2, Terminal.app, Windows Terminal) handle this fine. Fallback: if rendering issues are reported, the character set could be swapped to ASCII-only.
- **Idle timer imprecision** → The 1s tick means the screensaver could activate anywhere from 119s to 120s after last keypress. Imperceptible to the user.
