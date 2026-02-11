## MODIFIED Requirements

### Requirement: Agent registry
The server SHALL maintain an in-memory registry of connected agents. Each entry SHALL store:
- Agent ID (string, used as map key)
- Hostname, OS, Arch, IP (from heartbeat)
- PublicIP, City, Country (from heartbeat geo fields)
- CPU, Memory, Disk percentages (from heartbeat)
- Uptime in seconds (from heartbeat)
- Status: "online" or "offline"
- Last seen timestamp
- Active WebSocket connection reference

The registry SHALL be safe for concurrent access from multiple goroutines.

#### Scenario: New agent connects and sends heartbeat
- **WHEN** an agent connects and sends its first heartbeat
- **THEN** the registry SHALL create an entry with status "online" and populate all fields from the heartbeat payload, including geo fields

#### Scenario: Known agent sends heartbeat
- **WHEN** a registered agent sends a subsequent heartbeat
- **THEN** the registry SHALL update the existing entry's metrics, geo fields, and last-seen timestamp

#### Scenario: Agent disconnects
- **WHEN** an agent's WebSocket connection is closed or errors
- **THEN** the registry SHALL mark that agent's status as "offline" and clear the connection reference
