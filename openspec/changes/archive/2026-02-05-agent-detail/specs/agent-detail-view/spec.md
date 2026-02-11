## ADDED Requirements

### Requirement: Agent info header
The detail view SHALL display the agent's hostname as the view title, along with: OS, architecture, IP address, status (● online / ○ offline), and uptime formatted as human-readable (e.g., "4d 12h", "2h 35m", "45m").

#### Scenario: Online agent detail
- **WHEN** the detail view is shown for an online agent
- **THEN** it SHALL display hostname, OS, arch, IP, ● online status, and formatted uptime

#### Scenario: Offline agent detail
- **WHEN** the detail view is shown for an offline agent
- **THEN** it SHALL display hostname, OS, arch, IP, ○ offline status, and the last known uptime

### Requirement: Resource progress bars
The detail view SHALL display horizontal progress bars for CPU, MEM, and DISK showing the current percentage value. Each bar SHALL use filled (█) and empty (░) block characters, with the current percentage displayed to the right.

#### Scenario: Progress bar rendering
- **WHEN** an agent has CPU at 23%
- **THEN** the CPU progress bar SHALL be approximately 23% filled with the text "23%" displayed beside it

#### Scenario: Offline agent bars
- **WHEN** the viewed agent is offline
- **THEN** the progress bars SHALL show empty bars with "—" instead of percentage values

### Requirement: Sparkline graphs
The detail view SHALL display a sparkline graph below each resource progress bar, showing the metric history over time. The sparkline SHALL use Unicode block characters (▁▂▃▄▅▆▇█) where each character represents one sample mapped to 8 levels across the 0-100% range.

#### Scenario: Full history sparkline
- **WHEN** an agent has 60 samples of CPU history
- **THEN** the sparkline SHALL render 60 characters showing the trend from oldest (left) to newest (right), with "30m" label

#### Scenario: Partial history sparkline
- **WHEN** an agent has only 10 samples of CPU history
- **THEN** the sparkline SHALL render 10 characters (not padded to 60)

#### Scenario: Empty history sparkline
- **WHEN** an agent has no history yet
- **THEN** no sparkline SHALL be displayed for that metric

### Requirement: View navigation
The user SHALL press `Enter` on the dashboard to open the detail view for the selected agent. The user SHALL press `Esc` to return to the dashboard. The `q` key SHALL still quit the application from the detail view.

#### Scenario: Enter opens detail
- **WHEN** the user presses `Enter` on the dashboard with an agent selected
- **THEN** the TUI SHALL switch to the detail view for that agent

#### Scenario: Esc returns to dashboard
- **WHEN** the user presses `Esc` in the detail view
- **THEN** the TUI SHALL return to the dashboard with the previous selection preserved

#### Scenario: Quit from detail
- **WHEN** the user presses `q` in the detail view
- **THEN** the TUI SHALL exit cleanly

### Requirement: Live updates in detail view
The detail view SHALL continue receiving agent updates while displayed. The metrics, progress bars, and sparklines SHALL update in real-time as new heartbeats arrive.

#### Scenario: Heartbeat while viewing detail
- **WHEN** a new heartbeat arrives for the agent being viewed
- **THEN** the progress bars and sparklines SHALL update to reflect the new data within 1 second
