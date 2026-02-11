### Requirement: WebSocket connection
The agent SHALL connect to the server via WebSocket using a configurable server URL (e.g., `wss://tunnel.example.com/ws`). The connection SHALL use gorilla/websocket's `DefaultDialer`. When a token is configured, the agent SHALL include an `Authorization: Bearer <token>` HTTP header in the WebSocket dial request.

#### Scenario: Successful connection without token
- **WHEN** the agent starts with a valid server URL and no token configured
- **THEN** it SHALL establish a WebSocket connection without an `Authorization` header

#### Scenario: Successful connection with token
- **WHEN** the agent starts with a valid server URL and a token configured
- **THEN** it SHALL establish a WebSocket connection with an `Authorization: Bearer <token>` header

#### Scenario: Server rejects token
- **WHEN** the agent presents a token that the server does not accept
- **THEN** the dial SHALL fail and the agent SHALL retry using exponential backoff

#### Scenario: Server unreachable at startup
- **WHEN** the agent cannot reach the server on initial connection
- **THEN** it SHALL retry using exponential backoff (not crash)

### Requirement: Agent ID generation
The agent SHALL obtain its ID by calling a persistent ID loader that reads from `$HOME/.ronin-agent-id` (creating the file on first run). The ID format SHALL remain `<hostname>-<4 random hex chars>`. If the file cannot be read or written, the agent SHALL fall back to generating a random ID for the session.

#### Scenario: Agent ID format
- **WHEN** the agent starts
- **THEN** its ID SHALL match the pattern `<hostname>-[0-9a-f]{4}`

#### Scenario: Agent restarted
- **WHEN** the agent process restarts on the same machine
- **THEN** it SHALL use the same ID as the previous run (read from the ID file)

### Requirement: Heartbeat loop
The agent SHALL send a heartbeat message every 30 seconds (configurable via `--interval` flag). The heartbeat payload SHALL include: hostname, os, arch, ip, cpu_pct, mem_pct, disk_pct, uptime_secs, version, firewall_on, disk_encrypted, pending_updates, and compliance_ts. The session loop SHALL also process incoming messages from the read loop goroutine.

#### Scenario: Periodic heartbeat
- **WHEN** the agent is connected
- **THEN** it SHALL send a heartbeat message at the configured interval

#### Scenario: First heartbeat on connect
- **WHEN** the agent establishes a WebSocket connection
- **THEN** it SHALL send a heartbeat immediately (not wait for the first interval)

#### Scenario: Heartbeat includes compliance data
- **WHEN** the agent sends a heartbeat
- **THEN** the payload SHALL include instant compliance checks (firewall_on, disk_encrypted) and cached daily scan results (pending_updates, compliance_ts)

#### Scenario: Incoming message during session
- **WHEN** the read loop delivers a message from the server
- **THEN** the session loop SHALL dispatch it by type (e.g., `update.start` triggers the update handler)

### Requirement: System metrics collection
The agent SHALL collect system metrics using gopsutil/v3:
- CPU usage percentage (averaged across all cores)
- Memory usage percentage
- Disk usage percentage (root partition)
- System uptime in seconds
- Hostname, OS, architecture, and primary local IP

#### Scenario: Metrics collection succeeds
- **WHEN** the heartbeat timer fires
- **THEN** the agent SHALL collect fresh metrics and include them in the heartbeat payload

#### Scenario: Partial metrics failure
- **WHEN** one metric (e.g., CPU) fails to collect
- **THEN** the agent SHALL send the heartbeat with a zero value for that metric (not skip the heartbeat)

### Requirement: Exponential backoff reconnection
The agent SHALL reconnect to the server on connection loss using exponential backoff: starting at 1 second, doubling each attempt, capped at 60 seconds. The backoff SHALL reset to 1 second after a successful connection.

#### Scenario: Connection lost
- **WHEN** the WebSocket connection is closed unexpectedly
- **THEN** the agent SHALL attempt to reconnect after 1 second

#### Scenario: Repeated failures
- **WHEN** reconnection fails multiple times in a row
- **THEN** the delay between attempts SHALL double each time (1s, 2s, 4s, 8s, ...) up to 60 seconds

#### Scenario: Successful reconnection
- **WHEN** a reconnection attempt succeeds
- **THEN** the backoff delay SHALL reset to 1 second and the heartbeat loop SHALL resume

### Requirement: Graceful shutdown
The agent SHALL handle SIGINT and SIGTERM by closing the WebSocket connection cleanly and exiting. In direct mode (started with CLI flags), the agent SHALL create a signal-aware context using `signal.NotifyContext` and pass it to `Run()`. In service mode, the existing `kardianos/service` signal handling SHALL remain unchanged.

#### Scenario: SIGINT received in direct mode
- **WHEN** the agent process receives SIGINT while running in direct mode
- **THEN** the context SHALL be cancelled, the agent SHALL send a WebSocket close frame, and exit with code 0

#### Scenario: SIGTERM received in direct mode
- **WHEN** the agent process receives SIGTERM while running in direct mode
- **THEN** the context SHALL be cancelled, the agent SHALL send a WebSocket close frame, and exit with code 0

#### Scenario: Service mode signal handling unchanged
- **WHEN** the agent is running as an OS service
- **THEN** signal handling SHALL remain delegated to `kardianos/service` which calls `program.Stop()` to cancel the context

### Requirement: CLI flags
The agent binary SHALL accept the following command-line flags:
- `--server` (optional when config file exists): WebSocket server URL
- `--interval` (optional, default 30s): Heartbeat interval duration

The agent SHALL also accept subcommands before flags:
- `install --server <url> [--interval <duration>]`: Register as system service
- `uninstall`: Remove system service
- `update`: Request the latest version from the server and apply if newer

When no subcommand is provided, the agent runs in normal mode (connecting to the server).

#### Scenario: Missing server flag with config file
- **WHEN** the agent is started without `--server` and a config file exists
- **THEN** it SHALL read the server URL from the config file and start normally

#### Scenario: Missing server flag without config file
- **WHEN** the agent is started without `--server` and no config file exists
- **THEN** it SHALL print a usage message and exit with a non-zero code

#### Scenario: Install subcommand
- **WHEN** the agent is started with `install --server wss://example.com/ws`
- **THEN** it SHALL register as a system service and exit

#### Scenario: Uninstall subcommand
- **WHEN** the agent is started with `uninstall`
- **THEN** it SHALL remove the system service and exit

#### Scenario: Update subcommand
- **WHEN** the agent is started with `update`
- **THEN** it SHALL connect to the server, request the latest version, apply if newer, and exit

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
