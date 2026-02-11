## ADDED Requirements

### Requirement: Server-side event log
The server SHALL maintain an in-memory ring buffer of recent events (capacity 100). Each event SHALL contain:
- `Timestamp` (time.Time)
- `Type` (string): one of "heartbeat", "connect", "disconnect", "alert"
- `AgentID` (string)
- `Detail` (string): human-readable summary (e.g., "cpu:23% mem:45% disk:67%")

The server SHALL write events when: an agent connects, an agent disconnects, a heartbeat is processed, or an alert threshold is crossed.

#### Scenario: Connect event
- **WHEN** a new agent connects via WebSocket
- **THEN** the server SHALL add a "connect" event to the log with the agent's ID

#### Scenario: Disconnect event
- **WHEN** an agent's WebSocket connection is closed
- **THEN** the server SHALL add a "disconnect" event to the log with the agent's ID

#### Scenario: Heartbeat event
- **WHEN** the server processes a heartbeat
- **THEN** the server SHALL add a "heartbeat" event with a detail string showing key metrics (e.g., "cpu:23% mem:45% disk:67%")

#### Scenario: Ring buffer overflow
- **WHEN** the event log reaches capacity (100 events)
- **THEN** the oldest event SHALL be overwritten by the newest event

### Requirement: Event log channel for TUI
The server SHALL expose a `Events <-chan []Event` channel that emits snapshots of the event log whenever a new event is added. The channel SHALL use non-blocking sends (drop if TUI is slow), matching the existing `Updates` channel pattern.

#### Scenario: TUI receives event updates
- **WHEN** a new event is added to the log
- **THEN** a snapshot of recent events SHALL be sent on the Events channel

#### Scenario: Channel is non-blocking
- **WHEN** the Events channel is full
- **THEN** the server SHALL drop the update rather than block

### Requirement: Activity log panel in dashboard
The dashboard SHALL render an activity log panel at the bottom showing the most recent events that fit in the available space. Each log line SHALL display: timestamp (HH:MM:SS), status indicator (● for heartbeat/connect, ○ for disconnect, ▲ for alert), agent ID, event type, and detail string.

#### Scenario: Log panel with events
- **WHEN** events exist in the log
- **THEN** the dashboard SHALL display them newest-first in the log panel, limited to available vertical space

#### Scenario: Empty log
- **WHEN** no events have occurred yet
- **THEN** the log panel SHALL display "Waiting for agents..." in dim text

#### Scenario: Log panel sizing
- **WHEN** the terminal height is limited
- **THEN** the log panel SHALL show a maximum of 5 log lines, giving priority to the fleet table
