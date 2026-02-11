## ADDED Requirements

### Requirement: Open and initialize the database
The store SHALL open (or create) a SQLite database at the given file path using `modernc.org/sqlite`. On open, it SHALL create the `agent_snapshots` and `metrics` tables if they do not exist. It SHALL enable WAL journal mode.

#### Scenario: First run — DB does not exist
- **WHEN** the store is opened with a path where no file exists
- **THEN** the database file SHALL be created, both tables SHALL be created, and WAL mode SHALL be enabled

#### Scenario: Subsequent run — DB already exists
- **WHEN** the store is opened with a path where the database already exists
- **THEN** the existing data SHALL be preserved and no tables SHALL be dropped or recreated

#### Scenario: Close
- **WHEN** `Close()` is called
- **THEN** the database connection SHALL be closed cleanly

### Requirement: Save heartbeat data
On each heartbeat, the store SHALL upsert the agent's snapshot and append a metric row.

The `agent_snapshots` table SHALL have columns: `agent_id TEXT PRIMARY KEY`, `payload TEXT` (full HeartbeatPayload as JSON), `last_seen DATETIME`.

The `metrics` table SHALL have columns: `agent_id TEXT`, `ts DATETIME`, `cpu REAL`, `mem REAL`, `disk REAL`. An index SHALL exist on `(agent_id, ts)`.

#### Scenario: First heartbeat from a new agent
- **WHEN** `SaveHeartbeat` is called for an agent not yet in `agent_snapshots`
- **THEN** a new row SHALL be inserted into `agent_snapshots` with the full payload as JSON and the current timestamp, AND a new row SHALL be appended to `metrics` with cpu, mem, disk values and the current timestamp

#### Scenario: Subsequent heartbeat from a known agent
- **WHEN** `SaveHeartbeat` is called for an agent already in `agent_snapshots`
- **THEN** the existing `agent_snapshots` row SHALL be updated (upserted) with the new payload and timestamp, AND a new row SHALL be appended to `metrics`

### Requirement: Load agent snapshots on startup
The store SHALL provide a method to load all rows from `agent_snapshots`, returning the agent ID, the deserialized HeartbeatPayload, and the last-seen timestamp for each.

#### Scenario: Load with persisted agents
- **WHEN** `LoadAgents` is called and the `agent_snapshots` table has rows
- **THEN** all rows SHALL be returned with their agent ID, deserialized HeartbeatPayload, and last-seen time

#### Scenario: Load with empty database
- **WHEN** `LoadAgents` is called on a fresh database with no rows
- **THEN** an empty slice SHALL be returned

### Requirement: Load metric history for an agent
The store SHALL provide a method to load recent metric rows for a given agent, ordered by timestamp ascending, limited to a given count.

#### Scenario: Load metrics for sparkline fill
- **WHEN** `LoadMetrics` is called with an agent ID and a limit of 60
- **THEN** the most recent 60 metric rows (or fewer if not enough exist) SHALL be returned ordered oldest to newest

#### Scenario: No metrics for agent
- **WHEN** `LoadMetrics` is called for an agent with no metric rows
- **THEN** an empty slice SHALL be returned

### Requirement: Delete agent data
The store SHALL provide a method to delete all data for a given agent ID — both its snapshot row and all its metric rows.

#### Scenario: Delete existing agent
- **WHEN** `DeleteAgent` is called for an agent that exists in the store
- **THEN** the agent's `agent_snapshots` row and all `metrics` rows SHALL be deleted

#### Scenario: Delete non-existent agent
- **WHEN** `DeleteAgent` is called for an agent ID not in the store
- **THEN** no error SHALL occur

### Requirement: Prune old metrics
The store SHALL provide a method to delete all metric rows older than a given duration.

#### Scenario: Prune with old data
- **WHEN** `Prune` is called with a 7-day retention window and metrics older than 7 days exist
- **THEN** all metric rows with `ts` older than 7 days ago SHALL be deleted
- **AND** `agent_snapshots` rows SHALL NOT be affected

#### Scenario: Prune with no old data
- **WHEN** `Prune` is called and no metrics exceed the retention window
- **THEN** no rows SHALL be deleted
