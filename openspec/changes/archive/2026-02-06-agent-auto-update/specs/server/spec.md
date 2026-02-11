## ADDED Requirements

### Requirement: Send message to agent
The server registry SHALL provide a method to send a WebSocket message (text or binary) to a specific connected agent by ID. The method SHALL acquire a write lock on the agent's connection.

#### Scenario: Send text message to online agent
- **WHEN** a text message is sent to an online agent's ID
- **THEN** the message SHALL be written to that agent's WebSocket connection

#### Scenario: Send binary message to online agent
- **WHEN** a binary message is sent to an online agent's ID
- **THEN** the binary data SHALL be written as a binary WebSocket frame to that agent's connection

#### Scenario: Send to offline or unknown agent
- **WHEN** a message is sent to an agent that is offline or not in the registry
- **THEN** the method SHALL return an error

### Requirement: Push update to agent
The server SHALL provide a function that reads a binary file from disk and sends it to a specific agent: first an `update.start` JSON envelope, then the file contents as a binary WebSocket frame.

#### Scenario: Push update
- **WHEN** the user triggers an update push for an agent with a given binary path
- **THEN** the server SHALL send `update.start` followed by the binary contents to that agent

### Requirement: Handle update request from agent
The server SHALL handle incoming `update.request` messages from agents. It SHALL compare the agent's reported version with the version of the configured update binary. If a newer version is available, it SHALL respond with `update.start` + binary frame. If the agent is up to date, it SHALL respond with `update.none`.

#### Scenario: Agent requests update, newer version available
- **WHEN** an agent sends `update.request` with version "0.1.0" and the server has version "0.2.0"
- **THEN** the server SHALL respond with `update.start` + binary frame

#### Scenario: Agent requests update, already up to date
- **WHEN** an agent sends `update.request` with the same version as the server's binary
- **THEN** the server SHALL respond with `update.none`
