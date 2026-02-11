## MODIFIED Requirements

### Requirement: Per-agent metrics ring buffer
The server SHALL maintain a ring buffer of the last 60 metric samples for each agent. Each sample SHALL store CPU percentage, memory percentage, and disk percentage values from heartbeats.

On startup, ring buffers for persisted agents SHALL be pre-populated from the store's metric history (most recent 60 samples per agent, ordered oldest to newest). When live heartbeats arrive, new samples SHALL be appended to the ring buffer normally (potentially overwriting loaded historical samples as the buffer wraps).

#### Scenario: Heartbeat appends to history
- **WHEN** a heartbeat is received from an agent
- **THEN** the CPU, MEM, and DISK values SHALL be appended to that agent's ring buffer

#### Scenario: Buffer wraps at capacity
- **WHEN** the ring buffer has 60 samples and a new heartbeat arrives
- **THEN** the oldest sample SHALL be overwritten and the buffer SHALL contain exactly 60 samples

#### Scenario: New agent has empty history
- **WHEN** an agent first connects and has no persisted metrics in the store
- **THEN** its ring buffer SHALL be empty (zero samples)

#### Scenario: Agent loaded from store with metric history
- **WHEN** the server starts and the store has metric history for an agent
- **THEN** the agent's ring buffers SHALL be populated with the stored samples (up to 60, oldest to newest)

#### Scenario: Agent loaded from store with no metric history
- **WHEN** the server starts and the store has a snapshot for an agent but no metric rows
- **THEN** the agent's ring buffers SHALL be empty

### Requirement: History accessible via agent info
The agent info exposed to the TUI SHALL include the metrics history as ordered slices (oldest to newest) for CPU, MEM, and DISK.

#### Scenario: History ordering
- **WHEN** the TUI reads an agent's metric history
- **THEN** the values SHALL be ordered chronologically from oldest to newest

#### Scenario: Partial history
- **WHEN** an agent has sent fewer than 60 heartbeats since the server started (or since its history was loaded from the store)
- **THEN** the history slices SHALL contain only the available samples (length < 60)
