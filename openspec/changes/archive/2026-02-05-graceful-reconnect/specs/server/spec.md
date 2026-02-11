## MODIFIED Requirements

### Requirement: Agent registry
The server SHALL maintain an in-memory registry of connected agents. Each entry SHALL store:
- Agent ID (string, used as map key)
- Hostname, OS, Arch, IP (from heartbeat)
- Public IP, City, Country (from heartbeat)
- CPU, Memory, Disk percentages (from heartbeat)
- Uptime in seconds (from heartbeat)
- Status: "online" or "offline"
- Last seen timestamp
- Active WebSocket connection reference
- Metrics history ring buffers (CPU, Memory, Disk)

When an agent connects with an ID that already exists in the registry, the server SHALL preserve the existing metrics history (ring buffers) and update only the connection reference and status. When an agent connects with a new ID, the server SHALL create a fresh entry.

#### Scenario: New agent connects and sends heartbeat
- **WHEN** an agent connects and sends its first heartbeat
- **THEN** the registry SHALL create an entry with status "online" and populate all fields from the heartbeat payload

#### Scenario: Known agent reconnects
- **WHEN** an agent reconnects with an ID that already exists in the registry
- **THEN** the registry SHALL set its status to "online", update the connection reference, and preserve existing metrics history ring buffers

#### Scenario: Known agent sends heartbeat
- **WHEN** a registered agent sends a subsequent heartbeat
- **THEN** the registry SHALL update the existing entry's metrics and last-seen timestamp

#### Scenario: Agent disconnects
- **WHEN** an agent's WebSocket connection is closed or errors
- **THEN** the registry SHALL mark that agent's status as "offline" and clear the connection reference

## ADDED Requirements

### Requirement: Auto-purge stale offline agents
The server SHALL automatically remove agents from the registry that have been offline (last seen) for more than 1 hour. This check SHALL run on the existing offline-detection ticker (every 10 seconds).

#### Scenario: Agent offline for over 1 hour
- **WHEN** an agent's last-seen timestamp is more than 1 hour ago and its status is "offline"
- **THEN** the server SHALL delete the agent entry from the registry entirely

#### Scenario: Agent offline for less than 1 hour
- **WHEN** an agent has been offline for less than 1 hour
- **THEN** the server SHALL keep the agent entry in the registry with status "offline"

### Requirement: Manual agent deletion
The server registry SHALL provide a `Delete(id)` method that fully removes an agent entry from the map. This is used by the TUI to dismiss offline agents.

#### Scenario: Delete offline agent
- **WHEN** `Delete(id)` is called for an offline agent
- **THEN** the agent entry SHALL be removed from the registry map entirely

#### Scenario: Delete online agent
- **WHEN** `Delete(id)` is called for an online agent
- **THEN** the agent entry SHALL NOT be removed (online agents cannot be dismissed)
