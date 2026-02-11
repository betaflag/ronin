## MODIFIED Requirements

### Requirement: Agent info header
The detail view SHALL display the agent's hostname as the view title, along with: OS, architecture, local IP, public IP, location (city, country), status (● online / ○ offline), and uptime formatted as human-readable (e.g., "4d 12h", "2h 35m", "45m").

#### Scenario: Online agent detail
- **WHEN** the detail view is shown for an online agent
- **THEN** it SHALL display hostname, OS, arch, local IP, public IP, location, ● online status, and formatted uptime

#### Scenario: Offline agent detail
- **WHEN** the detail view is shown for an offline agent
- **THEN** it SHALL display hostname, OS, arch, last known IPs and location, ○ offline status, and the last known uptime

#### Scenario: Agent with no geo data
- **WHEN** the detail view is shown for an agent with empty geo fields
- **THEN** the public IP and location fields SHALL display `—`
