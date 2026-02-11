## Context

The dashboard shows a single-line summary per agent. The operator needs a way to drill into a specific agent and see richer metrics with historical context. The heartbeat already delivers CPU, MEM, and DISK every 30 seconds — we just discard previous values. This change adds a ring buffer to accumulate history and a detail view to visualize it.

## Goals / Non-Goals

**Goals:**
- Accumulate per-agent metric history server-side (ring buffer, 60 samples = 30 min)
- Render a detail view with agent info, progress bars, and sparkline graphs
- Add view routing between dashboard and detail (Enter/Esc)

**Non-Goals:**
- Software inventory (separate change, requires new protocol)
- Persistent history across `ronin` restarts
- Configurable history window or sample count
- Multiple graph scales (dual zoom)

## Decisions

### 1. Ring buffer as a fixed-size array with write index

Use a simple struct: `[60]float64` array + `count int` (to know how many samples have been written, capped at 60). On each heartbeat, write at `count % 60` and increment. To read, iterate from oldest to newest.

**Alternative considered:** Go slice with `append` and trim to last 60. Slightly simpler but allocates on every heartbeat. Fixed array is zero-alloc.

### 2. History stored inside the registry alongside AgentInfo

Add `CPUHist`, `MemHist`, `DiskHist` ring buffers directly to `AgentInfo`. The registry already receives every heartbeat update — it just appends to the buffers in the same `Update` call.

**Alternative considered:** Separate `HistoryStore` map. Cleaner separation but adds a second mutex and coordination. Not worth it for 3 extra fields on an existing struct.

### 3. Sparklines using Unicode block characters

Use the 8-level block characters `▁▂▃▄▅▆▇█` to render sparklines. Each character maps to a percentage range (0-12.5% = ▁, 12.5-25% = ▂, etc.). The sparkline width equals the number of available samples (grows from 1 to 60 as history accumulates).

No external library needed — just a function that maps `[]float64` → `string`.

### 4. Detail view receives full AgentInfo snapshots via existing channel

The TUI already polls `srv.Updates` for `[]AgentInfo`. When in detail view, the TUI finds the selected agent by ID from the snapshot and renders its detail. No new channel or data path needed.

The history data travels with the snapshot since it's part of `AgentInfo`. At 60 samples × 3 metrics × 8 bytes × 50 agents = ~72 KB per snapshot — negligible.

### 5. View routing via an enum state in the root model

The root `Model` in `app.go` gets a `view` field (`viewDashboard` or `viewDetail`) and a `selectedAgentID string`. Key handling dispatches based on view. The detail view is a render function, not a separate bubbletea model — keeps it simple since it has no interactive elements beyond Esc to go back.

## Risks / Trade-offs

- **History snapshots in channel add ~72 KB per update** → Negligible at this scale. If agent count grows 10x, revisit by sending history only on demand.
- **History lost on `ronin` restart** → Acceptable. Agents reconnect and history rebuilds within 30 minutes. Not worth persisting for v1.
- **Sparkline resolution limited to 8 levels** → 12.5% granularity per character. Good enough for visual trend detection. Exact values shown in the progress bar above.
