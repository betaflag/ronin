### Requirement: WebSocket endpoint
The server SHALL expose a WebSocket endpoint at `/ws` on a configurable listen address (default `localhost:9090`). It SHALL accept incoming WebSocket upgrade requests using gorilla/websocket. When a token is configured, the server SHALL validate the `Authorization: Bearer <token>` header BEFORE calling `upgrader.Upgrade`. Requests with a missing or invalid token SHALL receive HTTP 401 Unauthorized.

The `Start` method SHALL accept a `context.Context` and return an error. When `http.ListenAndServe` returns an error other than `http.ErrServerClosed`, it SHALL be returned to the caller.

#### Scenario: Agent connects without auth
- **WHEN** a client sends a WebSocket upgrade request to `/ws` and no token is configured on the server
- **THEN** the server SHALL upgrade the connection and begin reading messages

#### Scenario: Agent connects with valid token
- **WHEN** a client sends a WebSocket upgrade request to `/ws` with a valid `Authorization: Bearer <token>` header
- **THEN** the server SHALL upgrade the connection and begin reading messages

#### Scenario: Agent connects with invalid token
- **WHEN** a client sends a WebSocket upgrade request to `/ws` with an invalid `Authorization` header and the server has a token configured
- **THEN** the server SHALL respond with HTTP 401 and NOT upgrade the connection

#### Scenario: Agent connects without token when required
- **WHEN** a client sends a WebSocket upgrade request to `/ws` without an `Authorization` header and the server has a token configured
- **THEN** the server SHALL respond with HTTP 401 and NOT upgrade the connection

#### Scenario: Server starts on configured address
- **WHEN** the server is started with address `localhost:9090`
- **THEN** it SHALL listen and accept connections on that address

#### Scenario: Server port in use
- **WHEN** `Start` is called and the listen address is already in use
- **THEN** `Start` SHALL return the error to the caller (not call `log.Fatal`)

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

On startup, the server SHALL load persisted agent snapshots from the store and pre-populate the registry. Loaded agents SHALL have status "offline" and a nil connection. Their ring buffers SHALL be populated from stored metrics (see metrics-history spec). When a live agent reconnects with an ID that was loaded from the store, its entry SHALL be updated in place (preserving the loaded ring buffer data).

On each heartbeat, the server SHALL call the store's `SaveHeartbeat` method to persist the snapshot and metric row alongside the in-memory registry update.

On shutdown, the server SHALL close the store.

#### Scenario: New agent connects and sends heartbeat
- **WHEN** an agent connects and sends its first heartbeat
- **THEN** the registry SHALL create an entry with status "online" and populate all fields from the heartbeat payload, including device info and compliance fields
- **AND** the store SHALL persist the heartbeat snapshot and metric row

#### Scenario: Known agent reconnects
- **WHEN** an agent reconnects with an ID that already exists in the registry
- **THEN** the registry SHALL set its status to "online", update the connection reference, and preserve existing metrics history ring buffers

#### Scenario: Known agent sends heartbeat
- **WHEN** a registered agent sends a subsequent heartbeat
- **THEN** the registry SHALL update the existing entry's metrics, device info fields, compliance fields, and last-seen timestamp
- **AND** the store SHALL persist the updated snapshot and append a metric row

#### Scenario: Agent disconnects
- **WHEN** an agent's WebSocket connection is closed or errors
- **THEN** the registry SHALL mark that agent's status as "offline" and clear the connection reference

#### Scenario: Startup with persisted agents
- **WHEN** the server starts and the store contains agent snapshots
- **THEN** the registry SHALL be pre-populated with those agents, each with status "offline" and nil connection

#### Scenario: Startup with empty store
- **WHEN** the server starts and the store contains no agent snapshots
- **THEN** the registry SHALL start empty (current behavior)

### Requirement: Auto-purge stale offline agents
The server SHALL automatically remove agents from the registry that have been offline (last seen) for more than 1 hour. This check SHALL run on the existing offline-detection ticker (every 10 seconds). When an agent is purged from the registry, the server SHALL also delete that agent's data from the store.

#### Scenario: Agent offline for over 1 hour
- **WHEN** an agent's last-seen timestamp is more than 1 hour ago and its status is "offline"
- **THEN** the server SHALL delete the agent entry from the registry entirely
- **AND** the server SHALL delete the agent's data from the store

#### Scenario: Agent offline for less than 1 hour
- **WHEN** an agent has been offline for less than 1 hour
- **THEN** the server SHALL keep the agent entry in the registry with status "offline"

### Requirement: Manual agent deletion
The server registry SHALL provide a `Delete(id)` method that fully removes an agent entry from the map. This is used by the TUI to dismiss offline agents. When an agent is deleted, the server SHALL also delete that agent's data from the store.

#### Scenario: Delete offline agent
- **WHEN** `Delete(id)` is called for an offline agent
- **THEN** the agent entry SHALL be removed from the registry map entirely
- **AND** the agent's data SHALL be deleted from the store

#### Scenario: Delete online agent
- **WHEN** `Delete(id)` is called for an online agent
- **THEN** the agent entry SHALL NOT be removed (online agents cannot be dismissed)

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

### Requirement: Send message to agent
The server registry SHALL provide a method to send a WebSocket message (text or binary) to a specific connected agent by ID. The method SHALL acquire a write lock on the agent's connection.

#### Scenario: Send text message to online agent
- **WHEN** a text message is sent to an online agent's ID
- **THEN** the message SHALL be written to that agent's WebSocket connection

#### Scenario: Send binary message to online agent
- **WHEN** a binary message is sent to an online agent's ID
- **THEN** the binary data SHALL be written as a binary WebSocket frame to that agent's connection

#### Scenario: Send to offline or unknown agent
- **WHEN** a message is sent to an agent that is offline or not in the registry
- **THEN** the method SHALL return an error

### Requirement: Push update to agent
The server SHALL provide a function that reads a binary file from disk and sends it to a specific agent: first an `update.start` JSON envelope, then the file contents as a binary WebSocket frame.

#### Scenario: Push update
- **WHEN** the user triggers an update push for an agent with a given binary path
- **THEN** the server SHALL send `update.start` followed by the binary contents to that agent

### Requirement: Handle update request from agent
The server SHALL handle incoming `update.request` messages from agents. It SHALL compare the agent's reported version with the version of the configured update binary. If a newer version is available, it SHALL respond with `update.start` + binary frame. If the agent is up to date, it SHALL respond with `update.none`.

#### Scenario: Agent requests update, newer version available
- **WHEN** an agent sends `update.request` with version "0.1.0" and the server has version "0.2.0"
- **THEN** the server SHALL respond with `update.start` + binary frame

#### Scenario: Agent requests update, already up to date
- **WHEN** an agent sends `update.request` with the same version as the server's binary
- **THEN** the server SHALL respond with `update.none`

### Requirement: Tunnel WebSocket endpoint
The server SHALL expose a WebSocket endpoint at `/ws/tunnel` on the same HTTP mux as `/ws`. It SHALL validate the `Authorization: Bearer <token>` header using the same logic as the main `/ws` endpoint. The endpoint SHALL extract the `id` query parameter and register the WebSocket with the tunnel manager.

#### Scenario: Valid tunnel connection
- **WHEN** an agent dials `/ws/tunnel?id=<tunnel_id>` with a valid auth token
- **THEN** the server SHALL upgrade to WebSocket, register the connection with the tunnel manager, and block until the tunnel is done

#### Scenario: Missing tunnel ID
- **WHEN** a request to `/ws/tunnel` lacks the `id` query parameter
- **THEN** the server SHALL respond with HTTP 400

### Requirement: OpenShell server method
The server SHALL provide an `OpenShell(agentID string) (int, error)` method accessible to the TUI via a callback. It SHALL check for an existing tunnel, create one if needed, send `shell.open` to the agent, and return the local TCP port.

#### Scenario: Successful shell open
- **WHEN** `OpenShell` is called for an online agent
- **THEN** it SHALL return a TCP port that an SSH client can connect to

### Requirement: Tunnel cleanup on disconnect
When an agent's primary WebSocket handler exits (agent disconnects), the server SHALL check for and close any active tunnel associated with that agent.

#### Scenario: Agent disconnects with tunnel
- **WHEN** an agent's handleWS goroutine exits
- **THEN** any active tunnel for that agent SHALL be closed via the tunnel manager

### Requirement: Context-aware server lifecycle
The server's `Start` method SHALL accept a `context.Context` parameter. The offline detector goroutine SHALL select on `ctx.Done()` and return when the context is cancelled. The HTTP server shutdown SHALL remain in the separate `Shutdown()` method (not triggered by the context).

#### Scenario: Context cancelled during operation
- **WHEN** the context passed to `Start(ctx)` is cancelled
- **THEN** the offline detector goroutine SHALL stop its ticker and return

#### Scenario: Normal operation
- **WHEN** the server is started with a valid context
- **THEN** the offline detector SHALL continue running its 10-second ticker until the context is cancelled or the process exits
