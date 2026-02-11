## MODIFIED Requirements

### Requirement: Agent info header
The detail view SHALL display the agent's information inside a bordered panel using `lipgloss.DoubleBorder()` with the agent's hostname as the panel title. The panel SHALL contain: OS, architecture, IP address, public IP, location, device model, status (● online / ○ offline), and uptime formatted as human-readable. A live clock SHALL be displayed in the top-right of the panel title.

The device info SHALL be displayed as a "Device:" line between the location line and the status line. The line SHALL show the `model_name` if available, otherwise `model_id`, prefixed by manufacturer if it adds information.

The OS field SHALL display `platform_name` (e.g., "macOS 15.2") instead of the raw `os` value when available.

#### Scenario: Online agent with full device info
- **WHEN** the detail view is shown for an online macOS agent with model_name "MacBook Pro (16-inch, 2021, M1 Pro)"
- **THEN** it SHALL display inside a bordered panel titled with the hostname, showing OS as "macOS 15.2" and a "Device:" line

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
