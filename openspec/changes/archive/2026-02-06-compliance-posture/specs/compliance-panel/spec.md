## ADDED Requirements

### Requirement: Compliance panel in detail view
The detail view SHALL display a "Compliance" bordered panel below the Resources panel. The panel SHALL show three lines: Updates, Encryption, and Firewall.

#### Scenario: All checks compliant
- **WHEN** an online agent has 0 pending updates, disk encrypted, and firewall on
- **THEN** the compliance panel SHALL show all three lines with `●` green indicators

#### Scenario: Non-compliant check
- **WHEN** an agent has firewall off
- **THEN** the Firewall line SHALL show `▲` yellow indicator with "OFF"

#### Scenario: Updates line with count
- **WHEN** an agent has 3 pending updates and was last scanned 2 hours ago
- **THEN** the Updates line SHALL show `▲ 3 pending` with `(scanned 2h)` timestamp

#### Scenario: Updates not yet scanned
- **WHEN** an agent has pending_updates == -1
- **THEN** the Updates line SHALL show `… scanning`

#### Scenario: Offline agent compliance
- **WHEN** the detail view is shown for an offline agent
- **THEN** the compliance panel SHALL show the last known compliance data with dim styling

### Requirement: Compliance column in fleet table
The fleet table SHALL include a `CMP` column showing a combined compliance status indicator for each agent.

#### Scenario: All checks pass
- **WHEN** an agent has firewall on, disk encrypted, and 0 pending updates
- **THEN** the CMP column SHALL show `●` in green

#### Scenario: Any check fails
- **WHEN** an agent has at least one non-compliant check (firewall off, not encrypted, or pending updates > 0)
- **THEN** the CMP column SHALL show `▲` in yellow

#### Scenario: Not yet scanned
- **WHEN** an agent has pending_updates == -1 (daily scan not yet completed)
- **THEN** the CMP column SHALL show `—` in dim

#### Scenario: Offline agent
- **WHEN** an agent is offline
- **THEN** the CMP column SHALL show `—` in dim
