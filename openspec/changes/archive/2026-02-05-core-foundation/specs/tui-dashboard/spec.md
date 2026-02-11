## ADDED Requirements

### Requirement: TUI application shell
The TUI SHALL be built with bubbletea as the root framework. It SHALL start in full-screen alternate-screen mode and support view routing between different screens (dashboard is the only view in this change).

#### Scenario: TUI starts
- **WHEN** the `ronin` binary is launched
- **THEN** it SHALL display the dashboard view in full-screen mode

#### Scenario: Quit
- **WHEN** the user presses `q`
- **THEN** the TUI SHALL exit cleanly, restoring the terminal

### Requirement: Hacker aesthetic theme
The TUI SHALL use a dark background with neon green and cyan accent colors, styled with lipgloss. The theme SHALL define consistent styles for:
- Title/header bar
- Table rows (normal, selected, online, offline)
- Status indicators (online `●`, offline `○`, alert `▲`)
- Footer with key hints

#### Scenario: Visual consistency
- **WHEN** any view is rendered
- **THEN** it SHALL use the shared theme styles (no inline color definitions)

### Requirement: Fleet dashboard table
The dashboard SHALL display a table of all registered agents with columns:
- HOST (hostname)
- OS
- IP
- CPU %
- MEM %
- DISK %
- STATUS (● online, ○ offline)

The table SHALL sort agents with online agents first, then alphabetically by hostname.

#### Scenario: Agents appear in table
- **WHEN** agents are connected and sending heartbeats
- **THEN** each agent SHALL appear as a row in the fleet table with current metrics

#### Scenario: No agents connected
- **WHEN** no agents are registered
- **THEN** the dashboard SHALL display an empty table with a message indicating no agents are connected

#### Scenario: Agent goes offline
- **WHEN** an agent's status changes to offline
- **THEN** its row SHALL show `○` status and metric values SHALL display as `—` (dash)

### Requirement: Status bar
The dashboard SHALL display a status bar above the table showing:
- Count of online agents (e.g., "● 47 online")
- Count of offline agents (e.g., "○ 3 offline")

#### Scenario: Status bar reflects fleet state
- **WHEN** the agent registry changes
- **THEN** the status bar counts SHALL update to reflect the current online/offline counts

### Requirement: Table navigation
The user SHALL be able to navigate the agent table using:
- `j` or `↓`: Move selection down
- `k` or `↑`: Move selection up

The selected row SHALL be visually highlighted.

#### Scenario: Navigate with j/k
- **WHEN** the user presses `j`
- **THEN** the selection SHALL move down one row (wrapping to top at bottom)

#### Scenario: Navigate with arrow keys
- **WHEN** the user presses `↓`
- **THEN** the selection SHALL move down one row (same behavior as `j`)

### Requirement: Key hints footer
The dashboard SHALL display a footer showing available key bindings: `[Enter] Detail  [s] Shell  [f] Files  [a] Alerts  [q] Quit`

Note: Only `q` (quit) is functional in this change. The other keys are displayed but not yet wired to views.

#### Scenario: Footer is always visible
- **WHEN** the dashboard is displayed
- **THEN** the footer with key hints SHALL be visible at the bottom of the screen

### Requirement: Live refresh
The dashboard SHALL refresh its display on a 1-second ticker, pulling the latest agent data from the server's registry channel.

#### Scenario: Metrics update in real-time
- **WHEN** an agent sends a new heartbeat with changed CPU usage
- **THEN** the dashboard SHALL reflect the updated value within 1 second
