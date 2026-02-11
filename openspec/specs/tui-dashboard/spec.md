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

### Requirement: Live clock
The TIME readout in the header panel SHALL display the current date and time (format: `YYYY-MM-DD HH:MM:SS`) alongside the version string. The clock SHALL update every second using the existing tick mechanism.

#### Scenario: Clock ticks
- **WHEN** a second passes
- **THEN** the displayed time SHALL update to the current time

### Requirement: Fleet dashboard table
The dashboard SHALL display a table of all registered agents with columns:
- HOST (display name: alias if set, otherwise hostname)
- OS
- LOCATION
- CPU (mini bar)
- MEM (mini bar)
- DISK (mini bar)
- STATUS (● online, ○ offline, ▲ alert)
- CMP (combined compliance indicator)

The table SHALL sort agents with online agents first, then alphabetically by display name.

#### Scenario: Agents appear in table
- **WHEN** agents are connected and sending heartbeats
- **THEN** each agent SHALL appear as a row in the fleet table with its display name, mini bar metrics, and compliance indicator

#### Scenario: No agents connected
- **WHEN** no agents are registered
- **THEN** the dashboard SHALL display an empty table with a message indicating no agents are connected

#### Scenario: Agent goes offline
- **WHEN** an agent's status changes to offline
- **THEN** its row SHALL show `○` status, metric bars SHALL display as `—` (dash), and CMP SHALL show `—`

#### Scenario: Agent with no geo data
- **WHEN** an agent has empty city and country fields
- **THEN** the LOCATION column SHALL display `—`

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

### Requirement: Status bar
The dashboard header readout block SHALL display online/offline agent counts on the NODES line, replacing the previous standalone status bar below the banner.

#### Scenario: Status bar reflects fleet state
- **WHEN** the agent registry changes
- **THEN** the NODES readout counts SHALL update to reflect the current online/offline counts

### Requirement: Table navigation
The user SHALL be able to navigate the agent table using:
- `j` or `↓`: Move selection down
- `k` or `↑`: Move selection up
- `Enter`: Open detail view for the selected agent

The selected row SHALL be visually highlighted.

#### Scenario: Navigate with j/k
- **WHEN** the user presses `j`
- **THEN** the selection SHALL move down one row (wrapping to top at bottom)

#### Scenario: Navigate with arrow keys
- **WHEN** the user presses `↓`
- **THEN** the selection SHALL move down one row (same behavior as `j`)

#### Scenario: Enter opens agent detail
- **WHEN** the user presses `Enter` with an agent selected
- **THEN** the TUI SHALL switch to the agent detail view for that agent

### Requirement: Key hints footer
The dashboard SHALL display a footer showing available key bindings: `[Enter] Detail  [s] Shell  [f] Files  [a] Alerts  [d] Dismiss  [r] Rename  [m] Matrix  [q] Quit`

#### Scenario: Footer is always visible
- **WHEN** the dashboard is displayed
- **THEN** the footer with key hints SHALL be visible at the bottom of the screen

### Requirement: Rename text input mode
The user SHALL be able to press `r` on a selected agent in the dashboard to enter rename mode. In rename mode, the footer bar SHALL transform into a text input pre-filled with the current display name. The user SHALL press Enter to confirm the rename or Esc to cancel. While in rename mode, all other keybindings SHALL be disabled.

#### Scenario: Enter rename mode
- **WHEN** the user presses `r` with an agent selected
- **THEN** the footer SHALL display a text input pre-filled with the current display name (alias or hostname)

#### Scenario: Confirm rename
- **WHEN** the user types a new name and presses Enter
- **THEN** the alias SHALL be saved and the dashboard SHALL immediately display the new name

#### Scenario: Cancel rename
- **WHEN** the user presses Esc during rename
- **THEN** the rename SHALL be cancelled and the footer SHALL return to normal key hints

#### Scenario: Empty rename clears alias
- **WHEN** the user clears the text input and presses Enter
- **THEN** the alias SHALL be deleted and the agent SHALL display its hostname

### Requirement: Dismiss offline agent
The dashboard SHALL allow the user to dismiss an offline agent by pressing `d` when the agent is selected. Online agents SHALL NOT be dismissable. The dismiss action SHALL remove the agent from the server registry and update the dashboard immediately.

#### Scenario: Dismiss offline agent
- **WHEN** the user selects an offline agent and presses `d`
- **THEN** the agent SHALL be removed from the registry and disappear from the dashboard table

#### Scenario: Dismiss online agent blocked
- **WHEN** the user selects an online agent and presses `d`
- **THEN** nothing SHALL happen (the agent remains in the table)

### Requirement: Live refresh
The dashboard SHALL refresh its display on a 1-second ticker, pulling the latest agent data from the server's registry channel.

#### Scenario: Metrics update in real-time
- **WHEN** an agent sends a new heartbeat with changed CPU usage
- **THEN** the dashboard SHALL reflect the updated value within 1 second
