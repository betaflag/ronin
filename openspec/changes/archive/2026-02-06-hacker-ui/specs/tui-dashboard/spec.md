## MODIFIED Requirements

### Requirement: TUI application shell
The TUI SHALL be built with bubbletea as the root framework. It SHALL start in full-screen alternate-screen mode, show a brief splash screen, then display the dashboard. It SHALL support view routing between splash, dashboard, and detail screens.

#### Scenario: TUI starts
- **WHEN** the `ronin` binary is launched
- **THEN** it SHALL display the splash screen, then transition to the dashboard

#### Scenario: Quit
- **WHEN** the user presses `q`
- **THEN** the TUI SHALL exit cleanly, restoring the terminal

### Requirement: Hacker aesthetic theme
The TUI SHALL use a dark background with neon green and cyan accent colors, styled with lipgloss. The theme SHALL define consistent styles for:
- Title/header bar
- Table rows (normal, selected, online, offline)
- Status indicators (online `●`, offline `○`, alert `▲`)
- Footer with key hints
- Double-line box-drawing borders (`lipgloss.DoubleBorder()`) for all panels
- Panel title styles (rendered inline with the top border)
- Color-threshold styles for metric bars (green < 50%, yellow 50-80%, red > 80%)

#### Scenario: Visual consistency
- **WHEN** any view is rendered
- **THEN** it SHALL use the shared theme styles (no inline color definitions)

### Requirement: Bordered panel layout
The dashboard SHALL be rendered as a stack of bordered panels using `lipgloss.DoubleBorder()`:
1. **Header panel**: ASCII banner, version, status counts, live clock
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
The dashboard header panel SHALL display an ASCII art "RONIN" banner in neon green. The banner SHALL only be shown when terminal width >= 80 columns; otherwise, the plain "RONIN" text title SHALL be used.

#### Scenario: Wide terminal
- **WHEN** the terminal width is >= 80 columns
- **THEN** the header panel SHALL display the ASCII art RONIN banner

#### Scenario: Narrow terminal
- **WHEN** the terminal width is < 80 columns
- **THEN** the header panel SHALL display "RONIN" as bold neon green text

### Requirement: Live clock
The dashboard header panel SHALL display the current date and time (format: `YYYY-MM-DD HH:MM:SS`) aligned to the right side of the header. The clock SHALL update every second using the existing tick mechanism.

#### Scenario: Clock ticks
- **WHEN** a second passes
- **THEN** the displayed time SHALL update to the current time

### Requirement: Fleet dashboard table
The dashboard SHALL display a table of all registered agents with columns:
- HOST (hostname)
- OS
- LOCATION
- CPU (mini bar)
- MEM (mini bar)
- DISK (mini bar)
- STATUS (● online, ○ offline, ▲ alert)

The table SHALL sort agents with online agents first, then alphabetically by hostname.

#### Scenario: Agents appear in table
- **WHEN** agents are connected and sending heartbeats
- **THEN** each agent SHALL appear as a row in the fleet table with mini bar metrics

#### Scenario: No agents connected
- **WHEN** no agents are registered
- **THEN** the dashboard SHALL display an empty table with a message indicating no agents are connected

#### Scenario: Agent goes offline
- **WHEN** an agent's status changes to offline
- **THEN** its row SHALL show `○` status and metric bars SHALL display as `—` (dash)

### Requirement: Mini bar charts in table
The CPU, MEM, and DISK columns in the fleet table SHALL display 5-character inline bars using `▓` (filled) and `░` (empty) characters instead of plain percentage text. The bars SHALL be color-coded based on the metric value:
- Green (`#39FF14`): value < 50%
- Yellow (`#FFD700`): value 50–80%
- Red (`#FF3333`): value > 80%

#### Scenario: Low metric value
- **WHEN** an agent has CPU at 23%
- **THEN** the CPU column SHALL display approximately `▓░░░░` in green

#### Scenario: Medium metric value
- **WHEN** an agent has MEM at 65%
- **THEN** the MEM column SHALL display approximately `▓▓▓░░` in yellow

#### Scenario: High metric value
- **WHEN** an agent has CPU at 91%
- **THEN** the CPU column SHALL display approximately `▓▓▓▓▓` in red

#### Scenario: Offline agent bars
- **WHEN** an agent is offline
- **THEN** the metric columns SHALL display `—` in dim text
