## MODIFIED Requirements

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
