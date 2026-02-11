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
- `os_version` (string): OS version number (e.g., "15.2", "10.0.22631")
- `platform_name` (string): Human-readable OS name with version (e.g., "macOS 15.2", "Microsoft Windows 11 Pro")
- `model_id` (string): Hardware model identifier (e.g., "MacBookPro18,3", "Latitude 5540")
- `model_name` (string): Human-readable device model (e.g., "MacBook Pro (16-inch, 2021, M1 Pro)")
- `manufacturer` (string): Hardware manufacturer (e.g., "Apple Inc.", "Dell Inc.")
- `version` (string): Agent software version (e.g., "0.1.0")
- `firewall_on` (bool): Whether the OS firewall is enabled
- `disk_encrypted` (bool): Whether disk encryption is enabled (FileVault / BitLocker)
- `pending_updates` (int): Number of pending OS updates (-1 = not yet scanned)
- `compliance_ts` (string): ISO 8601 timestamp of the last update scan (empty if not yet scanned)

The device, version, and compliance fields SHALL be optional — zero values are valid.

#### Scenario: Agent sends heartbeat with compliance data
- **WHEN** the agent sends a heartbeat message
- **THEN** the envelope `type` SHALL be `"heartbeat"` and the payload SHALL contain all metrics fields plus compliance fields (`firewall_on`, `disk_encrypted`, `pending_updates`, `compliance_ts`)

#### Scenario: Agent sends heartbeat with version
- **WHEN** the agent sends a heartbeat message
- **THEN** the payload SHALL include a `version` field with the agent's build version

#### Scenario: Backward compatibility with older agents
- **WHEN** the server receives a heartbeat without the compliance fields
- **THEN** the server SHALL treat missing bool fields as false, missing int fields as 0, and process the heartbeat normally

### Requirement: Message type constants
The protocol package SHALL export string constants for all known message types: `TypeHeartbeat = "heartbeat"`, `TypeUpdateStart = "update.start"`, `TypeUpdateRequest = "update.request"`, `TypeUpdateNone = "update.none"`, `TypeShellOpen = "shell.open"`, `TypeShellReady = "shell.ready"`, `TypeShellClose = "shell.close"`.

#### Scenario: Code references message types
- **WHEN** code constructs or checks a message type
- **THEN** it SHALL use the exported constant, not a string literal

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

### Requirement: Backward compatible wire format
The heartbeat JSON payload SHALL use a flat key-value structure. New fields MAY be added to the payload without breaking older agents or servers. `json.Unmarshal` SHALL ignore unknown fields and zero-fill missing fields.

#### Scenario: New agent sends to old server
- **WHEN** a newer agent sends a heartbeat containing fields the server does not know about
- **THEN** the server SHALL ignore the unknown fields and process all known fields normally

#### Scenario: Old agent sends to new server
- **WHEN** an older agent sends a heartbeat missing fields the server expects
- **THEN** the server SHALL treat missing fields as zero values (empty string, 0) and process the heartbeat normally

### Requirement: Shell message types
The protocol SHALL define the following shell-related message types:
- `shell.open`: Server->agent signal to start a tunnel. Payload contains `tunnel_id` (string).
- `shell.ready`: Agent->server notification that the tunnel is connected. Payload contains `tunnel_id` (string).
- `shell.close`: Bidirectional signal to tear down a tunnel. Payload contains `tunnel_id` (string).

The protocol SHALL define typed payload structs: `ShellOpenPayload`, `ShellReadyPayload`, and `ShellClosePayload`, each with a `TunnelID string` field tagged `json:"tunnel_id"`.

#### Scenario: Server sends shell.open
- **WHEN** the server requests a shell on an agent
- **THEN** it SHALL send a `shell.open` envelope with payload `{"tunnel_id": "<uuid>"}`

#### Scenario: Agent sends shell.ready
- **WHEN** the agent has established the tunnel
- **THEN** it SHALL send a `shell.ready` envelope with payload `{"tunnel_id": "<uuid>"}`

#### Scenario: Either side sends shell.close
- **WHEN** a tunnel needs to be torn down
- **THEN** the initiator SHALL send a `shell.close` envelope with the `tunnel_id`
