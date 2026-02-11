## MODIFIED Requirements

### Requirement: Heartbeat loop
The agent SHALL send a heartbeat message every 30 seconds (configurable via `--interval` flag). The heartbeat payload SHALL include: hostname, os, arch, ip, cpu_pct, mem_pct, disk_pct, uptime_secs, and version. The session loop SHALL also process incoming messages from the read loop goroutine.

#### Scenario: Periodic heartbeat
- **WHEN** the agent is connected
- **THEN** it SHALL send a heartbeat message at the configured interval

#### Scenario: First heartbeat on connect
- **WHEN** the agent establishes a WebSocket connection
- **THEN** it SHALL send a heartbeat immediately (not wait for the first interval)

#### Scenario: Incoming message during session
- **WHEN** the read loop delivers a message from the server
- **THEN** the session loop SHALL dispatch it by type (e.g., `update.start` triggers the update handler)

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
