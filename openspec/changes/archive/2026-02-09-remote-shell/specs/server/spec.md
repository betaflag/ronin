## ADDED Requirements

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
