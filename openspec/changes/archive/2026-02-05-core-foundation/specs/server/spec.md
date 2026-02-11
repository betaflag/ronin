## ADDED Requirements

### Requirement: WebSocket endpoint
The server SHALL expose a WebSocket endpoint at `/ws` on a configurable listen address (default `localhost:9090`). It SHALL accept incoming WebSocket upgrade requests using gorilla/websocket.

#### Scenario: Agent connects
- **WHEN** a client sends a WebSocket upgrade request to `/ws`
- **THEN** the server SHALL upgrade the connection and begin reading messages

#### Scenario: Server starts on configured address
- **WHEN** the server is started with address `localhost:9090`
- **THEN** it SHALL listen and accept connections on that address

### Requirement: Agent registry
The server SHALL maintain an in-memory registry of connected agents. Each entry SHALL store:
- Agent ID (string, used as map key)
- Hostname, OS, Arch, IP (from heartbeat)
- CPU, Memory, Disk percentages (from heartbeat)
- Uptime in seconds (from heartbeat)
- Status: "online" or "offline"
- Last seen timestamp
- Active WebSocket connection reference

The registry SHALL be safe for concurrent access from multiple goroutines.

#### Scenario: New agent connects and sends heartbeat
- **WHEN** an agent connects and sends its first heartbeat
- **THEN** the registry SHALL create an entry with status "online" and populate all fields from the heartbeat payload

#### Scenario: Known agent sends heartbeat
- **WHEN** a registered agent sends a subsequent heartbeat
- **THEN** the registry SHALL update the existing entry's metrics and last-seen timestamp

#### Scenario: Agent disconnects
- **WHEN** an agent's WebSocket connection is closed or errors
- **THEN** the registry SHALL mark that agent's status as "offline" and clear the connection reference

### Requirement: Offline detection
The server SHALL mark an agent as "offline" if no heartbeat is received within 90 seconds (3x the 30-second heartbeat interval).

#### Scenario: Agent stops sending heartbeats
- **WHEN** 90 seconds pass without a heartbeat from a registered agent
- **THEN** the server SHALL set that agent's status to "offline"

#### Scenario: Agent resumes heartbeats
- **WHEN** an offline agent sends a new heartbeat
- **THEN** the server SHALL set that agent's status back to "online" and update all metrics

### Requirement: TUI integration channel
The server SHALL expose a Go channel that emits agent registry snapshots whenever the registry state changes (connect, disconnect, heartbeat). The TUI reads from this channel to update its display.

#### Scenario: Heartbeat updates trigger notification
- **WHEN** a heartbeat updates an agent's metrics in the registry
- **THEN** a snapshot of the updated agent list SHALL be sent on the TUI channel

#### Scenario: Channel is non-blocking
- **WHEN** the TUI channel is full (slow consumer)
- **THEN** the server SHALL drop the update rather than block message processing
