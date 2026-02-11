## 1. Dependencies

- [x] 1.1 Add `modernc.org/sqlite` dependency to go.mod

## 2. Store Package

- [x] 2.1 Create `internal/store/store.go` with `Store` struct, `Open(path)` and `Close()` — opens SQLite DB, creates tables (`agent_snapshots`, `metrics`) and index if not exist, enables WAL mode
- [x] 2.2 Implement `SaveHeartbeat(agentID string, hb protocol.HeartbeatPayload)` — upserts `agent_snapshots` row (full payload as JSON) and appends `metrics` row (agent_id, ts, cpu, mem, disk)
- [x] 2.3 Implement `LoadAgents() []AgentSnapshot` — returns all rows from `agent_snapshots` with deserialized HeartbeatPayload and last_seen time
- [x] 2.4 Implement `LoadMetrics(agentID string, limit int) []MetricRow` — returns most recent N metric rows for an agent, ordered oldest to newest
- [x] 2.5 Implement `DeleteAgent(agentID string)` — deletes snapshot row and all metric rows for the agent
- [x] 2.6 Implement `Prune(olderThan time.Duration)` — deletes all metric rows older than the retention window

## 3. Server Integration

- [x] 3.1 Add `Store` field to `Server` struct and open the store in `server.New()` (DB path: `~/.ronin/ronin.db`)
- [x] 3.2 On startup, call `store.LoadAgents()` and `store.LoadMetrics()` to pre-populate the registry with persisted agents (status "offline", nil conn) and fill their ring buffers
- [x] 3.3 Call `store.Prune(7 days)` on startup after loading
- [x] 3.4 In `handleHeartbeat`, call `store.SaveHeartbeat()` after `Registry.Update()`
- [x] 3.5 In `Registry.MarkOfflineIfStale`, call `store.DeleteAgent()` when purging agents offline >1h
- [x] 3.6 In `Registry.Delete` (manual dismiss), call `store.DeleteAgent()`
- [x] 3.7 Close the store in `Server.Shutdown()`

## 4. Build Verification

- [x] 4.1 Run `make build-tui` and verify the binary builds and starts without errors
- [x] 4.2 Verify `~/.ronin/ronin.db` is created on first run with correct schema
