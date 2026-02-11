## MODIFIED Requirements

### Requirement: Agent info header
The detail view SHALL display the agent's hostname as the view title, along with: OS, architecture, local IP, public IP, location (city, country), device model, version, status (● online / ○ offline), and uptime formatted as human-readable (e.g., "4d 12h", "2h 35m", "45m").

The device info SHALL be displayed as a "Device:" line between the location line and the status line.

The OS field SHALL display `platform_name` when available.

The version SHALL be displayed in the info header. If the version is empty, it SHALL display `—`.

#### Scenario: Online agent with version
- **WHEN** the detail view is shown for an online agent with version "0.2.0"
- **THEN** the info header SHALL include "v0.2.0"

#### Scenario: Agent without version
- **WHEN** the detail view is shown for an agent with empty version
- **THEN** the version field SHALL display `—`

## ADDED Requirements

### Requirement: Update keybind
The detail view SHALL allow the user to press `u` to push an update to the currently viewed agent. The update SHALL read a binary file from a configured path and push it via the server. Only online agents can be updated.

#### Scenario: Push update to online agent
- **WHEN** the user presses `u` on the detail view of an online agent
- **THEN** the TUI SHALL trigger an update push using the configured binary path

#### Scenario: Push update to offline agent
- **WHEN** the user presses `u` on the detail view of an offline agent
- **THEN** nothing SHALL happen
