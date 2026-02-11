## ADDED Requirements

### Requirement: Per-agent metrics ring buffer
The server SHALL maintain a ring buffer of the last 60 metric samples for each agent. Each sample SHALL store CPU percentage, memory percentage, and disk percentage values from heartbeats.

#### Scenario: Heartbeat appends to history
- **WHEN** a heartbeat is received from an agent
- **THEN** the CPU, MEM, and DISK values SHALL be appended to that agent's ring buffer

#### Scenario: Buffer wraps at capacity
- **WHEN** the ring buffer has 60 samples and a new heartbeat arrives
- **THEN** the oldest sample SHALL be overwritten and the buffer SHALL contain exactly 60 samples

#### Scenario: New agent has empty history
- **WHEN** an agent first connects
- **THEN** its ring buffer SHALL be empty (zero samples)

### Requirement: History accessible via agent info
The agent info exposed to the TUI SHALL include the metrics history as ordered slices (oldest to newest) for CPU, MEM, and DISK.

#### Scenario: History ordering
- **WHEN** the TUI reads an agent's metric history
- **THEN** the values SHALL be ordered chronologically from oldest to newest

#### Scenario: Partial history
- **WHEN** an agent has sent fewer than 60 heartbeats since the server started
- **THEN** the history slices SHALL contain only the available samples (length < 60)
