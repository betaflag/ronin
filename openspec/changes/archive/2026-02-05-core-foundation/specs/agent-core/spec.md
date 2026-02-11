## ADDED Requirements

### Requirement: WebSocket connection
The agent SHALL connect to the server via WebSocket using a configurable server URL (e.g., `wss://tunnel.example.com/ws`). The connection SHALL use gorilla/websocket's `DefaultDialer`.

#### Scenario: Successful connection
- **WHEN** the agent starts with a valid server URL
- **THEN** it SHALL establish a WebSocket connection to that URL

#### Scenario: Server unreachable at startup
- **WHEN** the agent cannot reach the server on initial connection
- **THEN** it SHALL retry using exponential backoff (not crash)

### Requirement: Agent ID generation
The agent SHALL generate its ID at startup in the format `<hostname>-<4 random hex chars>` (e.g., `DESKTOP-A1B2-f3c9`). The ID SHALL remain constant for the lifetime of the process but is NOT persisted across restarts.

#### Scenario: Agent ID format
- **WHEN** the agent starts
- **THEN** its ID SHALL match the pattern `<hostname>-[0-9a-f]{4}`

### Requirement: Heartbeat loop
The agent SHALL send a heartbeat message every 30 seconds (configurable via `--interval` flag). The heartbeat payload SHALL include: hostname, os, arch, ip, cpu_pct, mem_pct, disk_pct, uptime_secs.

#### Scenario: Periodic heartbeat
- **WHEN** the agent is connected
- **THEN** it SHALL send a heartbeat message at the configured interval

#### Scenario: First heartbeat on connect
- **WHEN** the agent establishes a WebSocket connection
- **THEN** it SHALL send a heartbeat immediately (not wait for the first interval)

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
The agent SHALL handle SIGINT and SIGTERM by closing the WebSocket connection cleanly and exiting.

#### Scenario: SIGINT received
- **WHEN** the agent process receives SIGINT
- **THEN** it SHALL send a WebSocket close frame and exit with code 0

### Requirement: CLI flags
The agent binary SHALL accept the following command-line flags:
- `--server` (required): WebSocket server URL
- `--interval` (optional, default 30s): Heartbeat interval duration

#### Scenario: Missing server flag
- **WHEN** the agent is started without `--server`
- **THEN** it SHALL print a usage message and exit with a non-zero code
