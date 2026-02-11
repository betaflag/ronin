## MODIFIED Requirements

### Requirement: Agent registry
The server SHALL maintain an in-memory registry of connected agents. Each entry SHALL store:
- Agent ID (string, used as map key)
- Hostname, OS, Arch, IP (from heartbeat)
- Public IP, City, Country (from heartbeat)
- OS version, platform name, model identifier, model name, manufacturer (from heartbeat)
- CPU, Memory, Disk percentages (from heartbeat)
- Uptime in seconds (from heartbeat)
- Firewall on, disk encrypted, pending updates count, compliance scan timestamp (from heartbeat)
- Status: "online" or "offline"
- Last seen timestamp
- Active WebSocket connection reference
- Metrics history ring buffers (CPU, Memory, Disk)

When an agent connects with an ID that already exists in the registry, the server SHALL preserve the existing metrics history (ring buffers) and update only the connection reference and status. When an agent connects with a new ID, the server SHALL create a fresh entry.

The registry's `Update()` method SHALL accept the agent ID and a `protocol.HeartbeatPayload` struct. It SHALL NOT use positional arguments for individual heartbeat fields.

The registry SHALL be safe for concurrent access from multiple goroutines.

#### Scenario: New agent connects and sends heartbeat
- **WHEN** an agent connects and sends its first heartbeat
- **THEN** the registry SHALL create an entry with status "online" and populate all fields from the heartbeat payload, including device info and compliance fields

#### Scenario: Known agent reconnects
- **WHEN** an agent reconnects with an ID that already exists in the registry
- **THEN** the registry SHALL set its status to "online", update the connection reference, and preserve existing metrics history ring buffers

#### Scenario: Known agent sends heartbeat
- **WHEN** a registered agent sends a subsequent heartbeat
- **THEN** the registry SHALL update the existing entry's metrics, device info fields, compliance fields, and last-seen timestamp

#### Scenario: Agent disconnects
- **WHEN** an agent's WebSocket connection is closed or errors
- **THEN** the registry SHALL mark that agent's status as "offline" and clear the connection reference
