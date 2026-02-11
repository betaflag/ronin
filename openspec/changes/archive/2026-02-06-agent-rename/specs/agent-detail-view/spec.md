## MODIFIED Requirements

### Requirement: Agent info header
The detail view SHALL display the agent's information inside a bordered panel using `lipgloss.DoubleBorder()` with the agent's display name (alias if set, otherwise hostname) as the panel title. The panel SHALL contain: hostname (always shown), OS, architecture, IP address, public IP, location, device model, status (● online / ○ offline), and uptime formatted as human-readable. A live clock SHALL be displayed in the top-right of the panel title.

The device info SHALL be displayed as a "Device:" line between the location line and the status line. The line SHALL show the `model_name` if available, otherwise `model_id`, prefixed by manufacturer if it adds information.

The OS field SHALL display `platform_name` (e.g., "macOS 15.2") instead of the raw `os` value when available.

#### Scenario: Online agent with alias
- **WHEN** the detail view is shown for an agent with alias "Nicolas MacBook"
- **THEN** the panel title SHALL display "Nicolas MacBook" and the info section SHALL show the raw hostname

#### Scenario: Online agent without alias
- **WHEN** the detail view is shown for an agent with no alias
- **THEN** the panel title SHALL display the hostname

#### Scenario: Offline agent detail
- **WHEN** the detail view is shown for an offline agent
- **THEN** it SHALL display the last known device info alongside ○ offline status inside the bordered panel
