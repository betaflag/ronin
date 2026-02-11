## MODIFIED Requirements

### Requirement: Bordered panel layout
The dashboard SHALL be rendered as a stack of bordered panels using `lipgloss.DoubleBorder()`:
1. **Header panel**: ASCII banner on the left with right-aligned labeled readouts (NODES, UPLINK, TIME)
2. **Fleet panel**: Agent table with header and rows
3. **Log panel**: Activity log feed

Each panel SHALL fill the terminal width. Panels SHALL be stacked vertically using `lipgloss.JoinVertical()`.

#### Scenario: Full-width panels
- **WHEN** the dashboard is rendered
- **THEN** each panel SHALL span the full terminal width with double-line borders

#### Scenario: Narrow terminal fallback
- **WHEN** the terminal width is less than 60 columns
- **THEN** the dashboard SHALL omit borders and render in the current flat layout

### Requirement: ASCII art banner
The dashboard header panel SHALL display an ASCII art "RONIN" banner in neon green on the left side of the header. When terminal width >= 80 columns, the right side SHALL display labeled status readouts aligned to the right edge. When terminal width is < 80 columns, the header SHALL display "RONIN" as bold neon green text with status counts below.

#### Scenario: Wide terminal with readouts
- **WHEN** the terminal width is >= 80 columns
- **THEN** the header panel SHALL display the ASCII art RONIN banner on the left and labeled readouts (NODES, UPLINK, TIME) on the right

#### Scenario: Narrow terminal
- **WHEN** the terminal width is < 80 columns
- **THEN** the header panel SHALL display "RONIN" as bold neon green text

### Requirement: Header readout block
The header panel SHALL display a right-aligned readout block with exactly 3 labeled lines beside the ASCII banner:
1. **NODES**: Online count (green) and offline count (dim), e.g. `NODES  ● 1 online  ○ 0 offline`
2. **UPLINK**: Server listen address, e.g. `UPLINK  ws://localhost:9090`
3. **TIME**: Live clock and version, e.g. `TIME  2026-02-07 09:05:37  v0.1.0`

Labels (NODES, UPLINK, TIME) SHALL be rendered in dim text. Values SHALL use their standard styles (green for online, dim for offline/clock).

#### Scenario: Readouts display beside banner
- **WHEN** the dashboard header is rendered at width >= 80
- **THEN** the readout block SHALL appear to the right of the ASCII banner with dim labels and styled values

#### Scenario: Fleet counts update
- **WHEN** agents connect or disconnect
- **THEN** the NODES readout SHALL update to reflect current online/offline counts

#### Scenario: Clock updates
- **WHEN** a second passes
- **THEN** the TIME readout SHALL update to the current time

### Requirement: Status bar
The dashboard header readout block SHALL display online/offline agent counts on the NODES line, replacing the previous standalone status bar below the banner.

#### Scenario: Status bar reflects fleet state
- **WHEN** the agent registry changes
- **THEN** the NODES readout counts SHALL update to reflect the current online/offline counts

### Requirement: Live clock
The TIME readout in the header panel SHALL display the current date and time (format: `YYYY-MM-DD HH:MM:SS`) alongside the version string. The clock SHALL update every second using the existing tick mechanism.

#### Scenario: Clock ticks
- **WHEN** a second passes
- **THEN** the displayed time SHALL update to the current time
