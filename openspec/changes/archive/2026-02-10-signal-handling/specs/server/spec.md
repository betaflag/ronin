## ADDED Requirements

### Requirement: Context-aware server lifecycle
The server's `Start` method SHALL accept a `context.Context` parameter. The offline detector goroutine SHALL select on `ctx.Done()` and return when the context is cancelled. The HTTP server shutdown SHALL remain in the separate `Shutdown()` method (not triggered by the context).

#### Scenario: Context cancelled during operation
- **WHEN** the context passed to `Start(ctx)` is cancelled
- **THEN** the offline detector goroutine SHALL stop its ticker and return

#### Scenario: Normal operation
- **WHEN** the server is started with a valid context
- **THEN** the offline detector SHALL continue running its 10-second ticker until the context is cancelled or the process exits

## MODIFIED Requirements

### Requirement: WebSocket endpoint
The server SHALL expose a WebSocket endpoint at `/ws` on a configurable listen address (default `localhost:9090`). It SHALL accept incoming WebSocket upgrade requests using gorilla/websocket. When a token is configured, the server SHALL validate the `Authorization: Bearer <token>` header BEFORE calling `upgrader.Upgrade`. Requests with a missing or invalid token SHALL receive HTTP 401 Unauthorized.

The `Start` method SHALL accept a `context.Context` and return an error. When `http.ListenAndServe` returns an error other than `http.ErrServerClosed`, it SHALL be returned to the caller.

#### Scenario: Agent connects without auth
- **WHEN** a client sends a WebSocket upgrade request to `/ws` and no token is configured on the server
- **THEN** the server SHALL upgrade the connection and begin reading messages

#### Scenario: Agent connects with valid token
- **WHEN** a client sends a WebSocket upgrade request to `/ws` with a valid `Authorization: Bearer <token>` header
- **THEN** the server SHALL upgrade the connection and begin reading messages

#### Scenario: Agent connects with invalid token
- **WHEN** a client sends a WebSocket upgrade request to `/ws` with an invalid `Authorization` header and the server has a token configured
- **THEN** the server SHALL respond with HTTP 401 and NOT upgrade the connection

#### Scenario: Agent connects without token when required
- **WHEN** a client sends a WebSocket upgrade request to `/ws` without an `Authorization` header and the server has a token configured
- **THEN** the server SHALL respond with HTTP 401 and NOT upgrade the connection

#### Scenario: Server starts on configured address
- **WHEN** the server is started with address `localhost:9090`
- **THEN** it SHALL listen and accept connections on that address

#### Scenario: Server port in use
- **WHEN** `Start` is called and the listen address is already in use
- **THEN** `Start` SHALL return the error to the caller (not call `log.Fatal`)
