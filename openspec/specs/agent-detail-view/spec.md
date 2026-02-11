### Requirement: Agent info header
The detail view SHALL display the agent's information inside a bordered panel using `lipgloss.DoubleBorder()` with the agent's display name (alias if set, otherwise hostname) as the panel title. The panel SHALL contain: hostname (always shown), OS, architecture, IP address, public IP, location, device model, version, status (● online / ○ offline), and uptime formatted as human-readable. A live clock SHALL be displayed in the top-right of the panel title.

The device info SHALL be displayed as a "Device:" line between the location line and the status line. The line SHALL show the `model_name` if available, otherwise `model_id`, prefixed by manufacturer if it adds information.

The OS field SHALL display `platform_name` (e.g., "macOS 15.2") instead of the raw `os` value when available.

The version SHALL be displayed in the info header. If the version is empty, it SHALL display `—`.

#### Scenario: Online agent with alias
- **WHEN** the detail view is shown for an agent with alias "Nicolas MacBook"
- **THEN** the panel title SHALL display "Nicolas MacBook" and the info section SHALL show the raw hostname

#### Scenario: Online agent without alias
- **WHEN** the detail view is shown for an agent with no alias
- **THEN** the panel title SHALL display the hostname

#### Scenario: Online agent with full device info
- **WHEN** the detail view is shown for an online macOS agent with model_name "MacBook Pro (16-inch, 2021, M1 Pro)"
- **THEN** it SHALL display inside a bordered panel with OS as "macOS 15.2" and a "Device:" line

#### Scenario: Online agent with partial device info
- **WHEN** the detail view is shown for an agent that has model_id "Latitude 5540" and manufacturer "Dell Inc." but no model_name
- **THEN** the "Device:" line SHALL show "Dell Inc. Latitude 5540"

#### Scenario: Agent with no device info
- **WHEN** the detail view is shown for an agent with empty model_name, model_id, and manufacturer
- **THEN** the "Device:" line SHALL be omitted entirely

#### Scenario: Agent with no geo data
- **WHEN** the detail view is shown for an agent with empty geo fields
- **THEN** the public IP and location fields SHALL display `—`

#### Scenario: Online agent with version
- **WHEN** the detail view is shown for an online agent with version "0.2.0"
- **THEN** the info header SHALL include "v0.2.0"

#### Scenario: Agent without version
- **WHEN** the detail view is shown for an agent with empty version
- **THEN** the version field SHALL display `—`

#### Scenario: Offline agent detail
- **WHEN** the detail view is shown for an offline agent
- **THEN** it SHALL display the last known device info alongside ○ offline status inside the bordered panel

### Requirement: Bordered resource panel
The resource metrics (CPU, MEM, DISK progress bars and sparklines) SHALL be rendered inside a separate bordered panel titled "RESOURCES", using `lipgloss.DoubleBorder()`. This panel SHALL be stacked below the agent info panel.

#### Scenario: Resource panel layout
- **WHEN** the detail view is rendered
- **THEN** the progress bars and sparklines SHALL appear inside a bordered "RESOURCES" panel below the agent info panel

#### Scenario: Narrow terminal fallback
- **WHEN** the terminal width is less than 60 columns
- **THEN** the detail view SHALL omit borders and render in the current flat layout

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

### Requirement: Compliance panel
The detail view SHALL display a "Compliance" bordered panel using `lipgloss.DoubleBorder()` below the Resources panel. The panel SHALL show the compliance status of the agent with three check lines: Updates, Encryption, and Firewall.

#### Scenario: Compliant agent
- **WHEN** an online agent has 0 pending updates, disk encryption on, and firewall on
- **THEN** the compliance panel SHALL show all three lines with `●` green indicators and "ON" / "0 pending" text

#### Scenario: Non-compliant agent
- **WHEN** an agent has firewall off or disk not encrypted or pending updates > 0
- **THEN** the affected line SHALL show `▲` yellow indicator

#### Scenario: Updates with scan timestamp
- **WHEN** an agent was last scanned 2 hours ago with 0 pending updates
- **THEN** the Updates line SHALL show `● 0 pending` with `(scanned 2h)` relative timestamp

#### Scenario: Updates not yet scanned
- **WHEN** an agent has pending_updates == -1
- **THEN** the Updates line SHALL show `… scanning`

#### Scenario: Offline agent compliance
- **WHEN** the detail view is shown for an offline agent
- **THEN** the compliance panel SHALL show the last known compliance data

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

### Requirement: Update keybind
The detail view SHALL allow the user to press `u` to push an update to the currently viewed agent. The update SHALL read a binary file from a configured path and push it via the server. Only online agents can be updated.

#### Scenario: Push update to online agent
- **WHEN** the user presses `u` on the detail view of an online agent
- **THEN** the TUI SHALL trigger an update push using the configured binary path

#### Scenario: Push update to offline agent
- **WHEN** the user presses `u` on the detail view of an offline agent
- **THEN** nothing SHALL happen
