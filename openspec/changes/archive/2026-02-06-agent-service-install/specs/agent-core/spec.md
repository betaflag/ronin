## MODIFIED Requirements

### Requirement: CLI flags
The agent binary SHALL accept the following command-line flags:
- `--server` (optional when config file exists): WebSocket server URL
- `--interval` (optional, default 30s): Heartbeat interval duration

The agent SHALL also accept subcommands before flags:
- `install --server <url> [--interval <duration>]`: Register as system service
- `uninstall`: Remove system service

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
