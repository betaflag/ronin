## Context

`Registry.Update()` currently takes 17 positional string/float/int arguments. Every new heartbeat field requires changes in 6 places: payload struct, collector, sender, handler, Update signature, and AgentInfo copy. This friction slows down feature work and invites bugs from argument ordering.

## Goals / Non-Goals

**Goals:**
- `Registry.Update()` accepts `protocol.HeartbeatPayload` instead of positional args
- `handleHeartbeat()` passes the parsed payload directly — no field extraction
- Adding a new heartbeat field only requires: add to struct, populate in agent, copy in Update body, display in TUI

**Non-Goals:**
- Changing the wire format (stays flat JSON, fully backward compatible)
- Restructuring HeartbeatPayload into nested sub-structs (keep it flat and simple)
- Changing AgentInfo field names (TUI-facing names like `CPU`, `Mem` stay as-is)

## Decisions

### 1. Pass HeartbeatPayload to Registry.Update()

**Decision**: Change `Update(id string, ...17 args)` to `Update(id string, hb protocol.HeartbeatPayload)`.

**Rationale**: The signature never grows again. The body maps `hb.CPUPct → a.CPU` etc. — a few lines of explicit mapping is fine and keeps TUI-facing field names readable.

**Alternative considered**: Embed `HeartbeatPayload` inside `AgentInfo` to avoid any mapping. Rejected because AgentInfo has extra fields (Status, LastSeen, Conn, ring buffers) and different naming conventions — embedding would create confusion.

### 2. Keep wire format flat

**Decision**: No changes to JSON structure. The flat payload is already backward compatible via Go's `json.Unmarshal` (ignores unknown fields, zero-fills missing fields).

**Rationale**: Nesting adds complexity for no real benefit at this scale. The backward compat guarantee is already provided by JSON's tolerant parsing.

## Risks / Trade-offs

- **[Risk] Server imports protocol package** → Already the case, no new dependency.
- **[Trade-off] Field name mismatch** (`CPUPct` vs `CPU`) → 3 lines of explicit mapping is clearer than forcing naming consistency across wire format and TUI.
