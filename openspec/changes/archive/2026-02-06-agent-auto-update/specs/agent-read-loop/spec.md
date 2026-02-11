## ADDED Requirements

### Requirement: Agent read loop
The agent SHALL run a read goroutine during each WebSocket session that reads messages from the server. Received JSON envelopes SHALL be dispatched to a channel for processing by the main session loop. When the read encounters an error (connection closed), it SHALL signal the session to end.

#### Scenario: Server sends a message
- **WHEN** the server sends a JSON text message over the WebSocket
- **THEN** the agent SHALL unmarshal it as an Envelope and deliver it to the session handler

#### Scenario: Connection closed during read
- **WHEN** the read goroutine encounters a read error
- **THEN** it SHALL close the incoming channel, causing the session loop to exit and trigger reconnection

#### Scenario: Binary message received
- **WHEN** the server sends a binary WebSocket frame
- **THEN** the agent SHALL make the raw bytes available to the current message handler (e.g., update handler)
