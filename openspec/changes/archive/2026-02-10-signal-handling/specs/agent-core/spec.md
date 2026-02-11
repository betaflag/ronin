## MODIFIED Requirements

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
