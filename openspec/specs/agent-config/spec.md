### Requirement: Config file format
The agent SHALL support a JSON config file with the following fields:
- `server` (string, required): WebSocket server URL
- `interval` (string, optional): Heartbeat interval as a Go duration string (default "30s")
- `token` (string, optional): Pre-shared authentication token. When present, the agent sends it as an `Authorization: Bearer <token>` header during WebSocket dial.

#### Scenario: Valid config file
- **WHEN** the agent reads a config file containing `{"server": "wss://example.com/ws", "interval": "15s"}`
- **THEN** the agent SHALL use `wss://example.com/ws` as the server URL and 15 seconds as the heartbeat interval

#### Scenario: Config with only server
- **WHEN** the config file contains `{"server": "wss://example.com/ws"}`
- **THEN** the agent SHALL use the default interval of 30 seconds

#### Scenario: Valid config file with token
- **WHEN** the agent reads a config file containing `{"server": "wss://example.com/ws", "token": "SECRET"}`
- **THEN** the agent SHALL use `wss://example.com/ws` as the server URL and include `Authorization: Bearer SECRET` in the WebSocket dial

#### Scenario: Config without token field
- **WHEN** the config file contains `{"server": "wss://example.com/ws"}` with no `token` field
- **THEN** the agent SHALL dial without an `Authorization` header (backward compatible)

#### Scenario: Config with empty token
- **WHEN** the config file contains `{"server": "wss://example.com/ws", "token": ""}`
- **THEN** the agent SHALL dial without an `Authorization` header

### Requirement: Config file location
The config file SHALL be stored at a platform-standard system path:
- macOS: `/etc/ronin-agent/config.json`
- Windows: `C:\ProgramData\ronin-agent\config.json`

#### Scenario: Config path on macOS
- **WHEN** the agent looks for its config file on macOS
- **THEN** it SHALL read from `/etc/ronin-agent/config.json`

#### Scenario: Config path on Windows
- **WHEN** the agent looks for its config file on Windows
- **THEN** it SHALL read from `C:\ProgramData\ronin-agent\config.json`

### Requirement: Config resolution order
The agent SHALL resolve configuration using the following priority: CLI flags override config file values. If `--server` is provided as a flag, it takes precedence over the config file. If no flag is provided, the config file is read. If neither exists, the agent SHALL print an error and exit.

#### Scenario: Flag overrides config
- **WHEN** the agent is started with `--server wss://other.com/ws` and a config file exists with `server: wss://example.com/ws`
- **THEN** the agent SHALL use `wss://other.com/ws`

#### Scenario: No flag, config exists
- **WHEN** the agent is started without `--server` and a config file exists
- **THEN** the agent SHALL use the server URL from the config file

#### Scenario: No flag, no config
- **WHEN** the agent is started without `--server` and no config file exists
- **THEN** the agent SHALL print an error message and exit with a non-zero code

### Requirement: Install token flag
The `install` subcommand SHALL accept an optional `--token` flag. When provided, the token SHALL be stored in the config file alongside the server URL.

#### Scenario: Install with token
- **WHEN** the agent is run with `install --server wss://example.com/ws --token SECRET`
- **THEN** the config file SHALL contain `{"server": "wss://example.com/ws", "token": "SECRET"}`

#### Scenario: Install without token
- **WHEN** the agent is run with `install --server wss://example.com/ws` (no `--token`)
- **THEN** the config file SHALL contain `{"server": "wss://example.com/ws"}` with no token field
