## Context

The dashboard header panel currently renders the ASCII banner on the left with status counts and clock below it. The right half of the panel is empty space. The goal is to fill that space with labeled readouts for a "war room" aesthetic.

Current layout:
```
╔══════════════════════════════════════════════════════════════════╗
║ ██▀▀█ █▀▀█ █▀▀▄ ▀█▀ █▀▀▄                                      ║
║ █▄▄▀ █  █ █  █  █  █  █                                        ║
║ ▀ ▀▀ ▀▀▀▀ ▀  ▀ ▀▀▀ ▀  ▀                                      ║
║ ● 1 online  ○ 0 offline    2026-02-07 09:05:37                 ║
╚══════════════════════════════════════════════════════════════════╝
```

Target layout:
```
╔══════════════════════════════════════════════════════════════════╗
║ ██▀▀█ █▀▀█ █▀▀▄ ▀█▀ █▀▀▄       NODES  ● 1 online  ○ 0 offline║
║ █▄▄▀ █  █ █  █  █  █  █       UPLINK  ws://localhost:9090      ║
║ ▀ ▀▀ ▀▀▀▀ ▀  ▀ ▀▀▀ ▀  ▀         TIME  2026-02-07 09:05:37    ║
╚══════════════════════════════════════════════════════════════════╝
```

## Goals / Non-Goals

**Goals:**
- Fill the empty right side of the header with labeled status readouts
- Achieve a dense, operational "war room" aesthetic
- Keep the ASCII banner prominent on the left
- Show version somewhere in the readouts

**Non-Goals:**
- Changing the ASCII banner itself
- Adding new data sources or metrics to the header
- Changing the narrow-terminal fallback (< 60 cols)

## Decisions

### Side-by-side layout using lipgloss.JoinHorizontal

Render the banner and readout block independently, then join them horizontally with `lipgloss.JoinHorizontal(lipgloss.Top, banner, readouts)`. This keeps the two halves decoupled and lets lipgloss handle alignment.

Alternative: Manual string padding per line — fragile when banner width changes.

### Readout lines match banner height (3 lines)

The ASCII banner is exactly 3 lines. The readout block will also be 3 lines:
1. `NODES` — online/offline counts
2. `UPLINK` — server listen address
3. `TIME` — live clock + version

This avoids the 4th line that currently holds status+clock, making the header more compact (one fewer content line).

### Dim labels, bright values

Readout labels (NODES, UPLINK, TIME) use `ColorDim` for a subdued look. Values use their existing styles (green for online count, dim for offline count, dim for clock). This creates visual hierarchy — eyes are drawn to the values.

### Pass server address and version to TUI Model

The Model needs `serverAddr` and `version` strings. These are set once at startup from `main.go` and never change. Add them as fields on the Model struct, passed via `NewModel()`.

## Risks / Trade-offs

- **Horizontal space**: On terminals narrower than ~90 cols, the readouts may wrap or truncate. Mitigation: the narrow fallback (< 60) already omits the banner entirely, and between 60-80 we already use plain text title. The readouts only render alongside the full ASCII banner (width >= 80).
- **Banner width assumption**: The readout right-alignment depends on knowing the banner's rendered width. Mitigation: Use `lipgloss.Width()` to measure the banner dynamically rather than hardcoding.
