## MODIFIED Requirements

### Requirement: Config file format
The agent SHALL support a JSON config file with the following fields:
- `server` (string, required): WebSocket server URL
- `interval` (string, optional): Heartbeat interval as a Go duration string (default "30s")
- `token` (string, optional): Pre-shared authentication token. When present, the agent sends it as an `Authorization: Bearer <token>` header during WebSocket dial.

#### Scenario: Valid config file with token
- **WHEN** the agent reads a config file containing `{"server": "wss://example.com/ws", "token": "SECRET"}`
- **THEN** the agent SHALL use `wss://example.com/ws` as the server URL and include `Authorization: Bearer SECRET` in the WebSocket dial

#### Scenario: Config without token field
- **WHEN** the config file contains `{"server": "wss://example.com/ws"}` with no `token` field
- **THEN** the agent SHALL dial without an `Authorization` header (backward compatible)

#### Scenario: Config with empty token
- **WHEN** the config file contains `{"server": "wss://example.com/ws", "token": ""}`
- **THEN** the agent SHALL dial without an `Authorization` header

### Requirement: CLI flags
The `install` subcommand SHALL accept an optional `--token` flag. When provided, the token SHALL be stored in the config file alongside the server URL.

#### Scenario: Install with token
- **WHEN** the agent is run with `install --server wss://example.com/ws --token SECRET`
- **THEN** the config file SHALL contain `{"server": "wss://example.com/ws", "token": "SECRET"}`

#### Scenario: Install without token
- **WHEN** the agent is run with `install --server wss://example.com/ws` (no `--token`)
- **THEN** the config file SHALL contain `{"server": "wss://example.com/ws"}` with no token field
