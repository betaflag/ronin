## ADDED Requirements

### Requirement: Pre-shared token authentication
The system SHALL support an optional pre-shared token for authenticating WebSocket connections. When a token is configured on the server, clients MUST present the same token to connect. The token SHALL be transmitted as an `Authorization: Bearer <token>` HTTP header during the WebSocket upgrade handshake.

#### Scenario: Valid token presented
- **WHEN** a client sends a WebSocket upgrade request with `Authorization: Bearer <token>` and the token matches the server's configured token
- **THEN** the server SHALL upgrade the connection and proceed normally

#### Scenario: Invalid token presented
- **WHEN** a client sends a WebSocket upgrade request with an `Authorization` header containing an incorrect token
- **THEN** the server SHALL respond with HTTP 401 Unauthorized and NOT upgrade the connection

#### Scenario: Missing token when required
- **WHEN** a client sends a WebSocket upgrade request without an `Authorization` header and the server has a token configured
- **THEN** the server SHALL respond with HTTP 401 Unauthorized and NOT upgrade the connection

#### Scenario: No token configured on server
- **WHEN** the server is started without a `--token` flag (empty token)
- **THEN** the server SHALL accept all WebSocket connections without checking for an `Authorization` header

### Requirement: Constant-time token comparison
The server SHALL compare tokens using `crypto/subtle.ConstantTimeCompare` to prevent timing side-channel attacks.

#### Scenario: Token comparison timing
- **WHEN** the server compares a client-provided token against the configured token
- **THEN** the comparison SHALL take constant time regardless of how many characters match

### Requirement: Unauthenticated mode warning
When the server starts without a token configured, it SHALL log a warning message indicating that connections are unauthenticated.

#### Scenario: Server starts without token
- **WHEN** the server starts with no `--token` flag
- **THEN** it SHALL log `WARNING: No --token set. Server is accepting unauthenticated connections.`

#### Scenario: Server starts with token
- **WHEN** the server starts with `--token SECRET`
- **THEN** it SHALL NOT log an unauthenticated warning
