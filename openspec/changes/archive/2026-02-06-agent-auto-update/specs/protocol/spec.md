## ADDED Requirements

### Requirement: Update message types
The protocol SHALL define the following update-related message types:
- `update.start`: Server→agent signal that the next WebSocket message will be a binary frame containing the new agent binary. Payload is empty.
- `update.request`: Agent→server request for the latest version. Payload contains `version` (string) with the agent's current version.
- `update.none`: Server→agent response indicating no update is available. Payload is empty.

#### Scenario: Push update signal sent
- **WHEN** the server initiates an agent update
- **THEN** it SHALL send an `update.start` envelope (with empty payload) followed by a binary WebSocket frame containing the new executable

#### Scenario: Agent requests update
- **WHEN** the agent requests an update
- **THEN** it SHALL send an `update.request` envelope with payload `{"version": "<current_version>"}`

#### Scenario: No update available
- **WHEN** the server determines the agent is already up to date
- **THEN** it SHALL respond with an `update.none` envelope

## MODIFIED Requirements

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
- `os_version` (string): OS version number
- `platform_name` (string): Human-readable OS name with version
- `model_id` (string): Hardware model identifier
- `model_name` (string): Human-readable device model
- `manufacturer` (string): Hardware manufacturer
- `version` (string): Agent software version (e.g., "0.1.0")

The device and version fields SHALL be optional — an empty string is valid.

#### Scenario: Agent sends heartbeat with version
- **WHEN** the agent sends a heartbeat message
- **THEN** the payload SHALL include a `version` field with the agent's build version

#### Scenario: Backward compatibility with older agents
- **WHEN** the server receives a heartbeat without the version field
- **THEN** the server SHALL treat the missing field as an empty string
