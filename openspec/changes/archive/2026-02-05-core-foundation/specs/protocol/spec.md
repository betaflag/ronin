## ADDED Requirements

### Requirement: Message envelope format
Every message exchanged between agent and server SHALL use a JSON envelope with the following fields:
- `type` (string): Message type identifier
- `id` (string): Unique message ID (UUID v4)
- `agent_id` (string): Identifier of the originating agent
- `timestamp` (string): RFC 3339 formatted timestamp
- `payload` (object): Type-specific payload data

The envelope SHALL be serializable and deserializable using Go's `encoding/json`. The `payload` field SHALL be represented as `json.RawMessage` to allow deferred parsing.

#### Scenario: Valid envelope round-trip
- **WHEN** a message is marshaled to JSON and unmarshaled back
- **THEN** all envelope fields (type, id, agent_id, timestamp) SHALL be preserved exactly, and the payload SHALL be intact as raw JSON

#### Scenario: Missing required field
- **WHEN** a message is received with a missing `type` or `agent_id` field
- **THEN** the receiver SHALL treat it as an invalid message and discard it

### Requirement: Heartbeat message type
The system SHALL define a `heartbeat` message type with a payload containing:
- `hostname` (string)
- `os` (string): Operating system (e.g., "windows", "darwin")
- `arch` (string): Architecture (e.g., "amd64", "arm64")
- `ip` (string): Primary local IP address
- `cpu_pct` (float64): Current CPU usage percentage
- `mem_pct` (float64): Current memory usage percentage
- `disk_pct` (float64): Current disk usage percentage
- `uptime_secs` (int64): System uptime in seconds

#### Scenario: Agent sends heartbeat
- **WHEN** the agent sends a heartbeat message
- **THEN** the envelope `type` SHALL be `"heartbeat"` and the payload SHALL contain all required system metrics fields

### Requirement: Message type constants
The protocol package SHALL export string constants for all known message types. For this change, the only required constant is `TypeHeartbeat = "heartbeat"`.

#### Scenario: Code references message types
- **WHEN** code constructs or checks a message type
- **THEN** it SHALL use the exported constant, not a string literal
