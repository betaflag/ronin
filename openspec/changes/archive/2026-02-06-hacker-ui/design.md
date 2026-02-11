## Context

The TUI currently renders flat text with colored styles but no structural framing. The dashboard is a title, a status bar, a table, and a footer — no borders, no panels, no sense of enclosure. The detail view is similar. Visually it reads like terminal output, not a purpose-built interface.

The hacker aesthetic goal: dense, bordered panels with visible activity — the kind of terminal you see in movies when someone is "hacking the mainframe."

lipgloss already supports `Border()` with several built-in border styles including `DoubleBorder()`. bubbletea's tick mechanism already fires every second. The infrastructure is there; this is primarily a rendering overhaul.

## Goals / Non-Goals

**Goals:**
- Dashboard feels like a movie terminal: bordered panels, ASCII art banner, live clock, visual bars, scrolling event log
- Detail view gets the same bordered treatment
- All new visual elements degrade gracefully on small terminals
- No new external dependencies

**Non-Goals:**
- Animation effects (matrix rain, pulsing colors, typing effects) — too distracting for actual use
- Changing the data model or protocol
- Refactoring the bubbletea model structure (views stay as they are)
- Sound effects

## Decisions

### 1. Panel layout using lipgloss borders

Wrap each visual section in a lipgloss `DoubleBorder()` panel. The dashboard gets three panels stacked vertically:

```
╔══ RONIN ═══════════════════════════════════╗  ← Header panel (banner + status + clock)
║  ...                                       ║
╠══ FLEET ══════════════════════════════════╣  ← Fleet panel (table)
║  ...                                       ║
╠══ LOG ════════════════════════════════════╣  ← Log panel (event feed)
║  ...                                       ║
╚════════════════════════════════════════════╝
```

Implementation: render each section as a string, wrap each in a `lipgloss.NewStyle().Border(lipgloss.DoubleBorder())`. Use `lipgloss.JoinVertical()` to stack them. Set `Width()` on each panel to fill the terminal width.

**Alternative considered:** Single border around the whole view with internal divider lines (─). Less structured feel and harder to manage spacing. Full panel borders look more "terminal UI."

### 2. ASCII banner as a string constant

Store the RONIN banner as a raw string constant in `styles.go`:

```
██▀▀█ █▀▀█ █▀▀▄ ▀█▀ █▀▀▄
█▄▄▀ █  █ █  █  █  █  █
▀ ▀▀ ▀▀▀▀ ▀  ▀ ▀▀▀ ▀  ▀
```

Rendered in neon green. Only shown when terminal width >= 80 columns; on narrower terminals, fall back to the plain "RONIN" text title.

### 3. Live clock via existing tick

The TUI already has a 1-second `tickMsg`. On each tick, capture `time.Now()` and store it in the Model. Render it in the header panel's top-right corner: `2026-02-05 14:32:07`.

No new tick needed — piggyback on the existing one.

### 4. Mini bars in the dashboard table

Replace `23%` with a 5-character inline bar using block characters:

```
▓▓░░░  (low — green)
▓▓▓░░  (medium — yellow)
▓▓▓▓▓  (high — red)
```

Color thresholds: green < 50%, yellow 50–80%, red > 80%. Use `▓` for filled and `░` for empty. The percentage number is dropped from the table to save space — the bar IS the metric. Exact value is available in the detail view.

**Alternative considered:** Keep the number alongside the bar. Too wide for the table; the bar alone is sufficient at a glance.

### 5. Activity log as a server-side EventLog

Create an `EventLog` type in `internal/server/` — a ring buffer of recent events (capacity ~100). Each event has: timestamp, event type (heartbeat/connect/disconnect/alert), agent ID, and a detail string.

The server writes to the EventLog in `handleWS` (connect/disconnect) and `handleHeartbeat`. The log is exposed to the TUI alongside the existing `Updates` channel — simplest approach: include the event log snapshot in the same notification, or add a second channel.

Design choice: **include events in the same `[]AgentInfo` update flow** would require changing the type. Instead, add a separate `Events <-chan []Event` channel on the Server, with the same non-blocking send pattern. The TUI Model stores a `[]Event` slice and renders the most recent N that fit in the log panel.

### 6. Startup splash

Add a `viewSplash` state to the TUI. On init, start in splash view. After 2 seconds (via `tea.Tick`), auto-transition to dashboard. The splash renders the ASCII banner centered, plus "v0.1.0" and "SYSTEM ONLINE" in green.

User can skip by pressing any key.

### 7. Detail view bordered layout

Same double-border treatment. Two panels:

```
╔══ HOSTNAME ═══════════════════════════════╗  ← Info panel
║  OS / IP / Device / Status / Uptime        ║
╠══ RESOURCES ═════════════════════════════╣  ← Metrics panel
║  CPU / MEM / DISK bars + sparklines        ║
╚════════════════════════════════════════════╝
```

## Risks / Trade-offs

- **Small terminals** → Borders add 2-4 chars of width overhead. If terminal < 60 cols, borders eat too much space. Mitigation: use `m.width` to conditionally apply borders (skip on very narrow terminals).
- **Log channel adds memory** → 100-event ring buffer is ~10KB, negligible.
- **Splash may annoy power users** → Any key skips it. 2 seconds is short enough.
- **Double borders + Unicode bars assume a modern terminal** → Should work on all terminals that support bubbletea (which already requires Unicode). Not a real risk.
