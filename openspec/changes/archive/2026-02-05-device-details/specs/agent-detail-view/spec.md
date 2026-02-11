## MODIFIED Requirements

### Requirement: Agent info header
The detail view SHALL display the agent's hostname as the view title, along with: OS, architecture, IP address, public IP, location, device model, status (● online / ○ offline), and uptime formatted as human-readable (e.g., "4d 12h", "2h 35m", "45m").

The device info SHALL be displayed as a "Device:" line between the location line and the status line. The line SHALL show the `model_name` if available, otherwise `model_id`, prefixed by manufacturer if it adds information (e.g., "Dell Inc. Latitude 5540" but not "Apple Inc. MacBook Pro" since the Apple brand is implicit in the model name).

The OS field SHALL display `platform_name` (e.g., "macOS 15.2") instead of the raw `os` value (e.g., "darwin") when available.

#### Scenario: Online agent with full device info
- **WHEN** the detail view is shown for an online macOS agent with model_name "MacBook Pro (16-inch, 2021, M1 Pro)"
- **THEN** it SHALL display the OS as "macOS 15.2", and a "Device:" line showing "MacBook Pro (16-inch, 2021, M1 Pro)"

#### Scenario: Online agent with partial device info
- **WHEN** the detail view is shown for an agent that has model_id "Latitude 5540" and manufacturer "Dell Inc." but no model_name
- **THEN** the "Device:" line SHALL show "Dell Inc. Latitude 5540"

#### Scenario: Agent with no device info
- **WHEN** the detail view is shown for an agent with empty model_name, model_id, and manufacturer
- **THEN** the "Device:" line SHALL be omitted entirely

#### Scenario: Offline agent detail
- **WHEN** the detail view is shown for an offline agent
- **THEN** it SHALL display the last known device info (OS version, device model) alongside ○ offline status
