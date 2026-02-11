## MODIFIED Requirements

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

#### Scenario: Online agent with version
- **WHEN** the detail view is shown for an online agent with version "0.2.0"
- **THEN** the info header SHALL include "v0.2.0"

#### Scenario: Agent without version
- **WHEN** the detail view is shown for an agent with empty version
- **THEN** the version field SHALL display `—`

#### Scenario: Offline agent detail
- **WHEN** the detail view is shown for an offline agent
- **THEN** it SHALL display the last known device info alongside ○ offline status inside the bordered panel

## ADDED Requirements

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
