## ADDED Requirements

### Requirement: Handle shell.open message
The agent's session loop SHALL handle incoming `shell.open` messages by parsing the `ShellOpenPayload` and launching the tunnel setup in a new goroutine via `go a.openTunnel(ctx, conn, payload.TunnelID)`.

#### Scenario: Shell open received
- **WHEN** the agent receives a `shell.open` message from the server
- **THEN** it SHALL start the tunnel setup asynchronously without blocking the heartbeat loop

### Requirement: Thread-safe WebSocket writes
The agent SHALL use a `sync.Mutex` to serialize all writes to the primary WebSocket connection. This is necessary because the heartbeat ticker and the shell ready notification may write concurrently, and gorilla/websocket does not support concurrent writers.

#### Scenario: Concurrent write from heartbeat and shell.ready
- **WHEN** the heartbeat ticker fires while a `shell.ready` message is being sent
- **THEN** the writes SHALL be serialized via mutex (no concurrent WriteMessage calls)
