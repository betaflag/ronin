## MODIFIED Requirements

### Requirement: Message type constants
The protocol package SHALL export string constants for all known message types: `TypeHeartbeat = "heartbeat"`, `TypeUpdateStart = "update.start"`, `TypeUpdateRequest = "update.request"`, `TypeUpdateNone = "update.none"`, `TypeShellOpen = "shell.open"`, `TypeShellReady = "shell.ready"`, `TypeShellClose = "shell.close"`.

#### Scenario: Code references message types
- **WHEN** code constructs or checks a message type
- **THEN** it SHALL use the exported constant, not a string literal

## ADDED Requirements

### Requirement: Shell message types
The protocol SHALL define the following shell-related message types:
- `shell.open`: Server→agent signal to start a tunnel. Payload contains `tunnel_id` (string).
- `shell.ready`: Agent→server notification that the tunnel is connected. Payload contains `tunnel_id` (string).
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
