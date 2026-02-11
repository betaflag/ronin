## Why

`Registry.Update()` takes 17 positional arguments and every new heartbeat field requires changes across 6 files. This makes the protocol fragile and painful to extend. Before adding more features (remote shell, file browser, alerts), the internal plumbing needs to support adding fields without signature changes.

## What Changes

- `Registry.Update()` takes `protocol.HeartbeatPayload` instead of 17 positional args
- `handleHeartbeat()` passes the parsed payload directly to `Update()`
- Wire format stays flat JSON — no breaking changes for agents

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `server`: `Registry.Update()` signature changes from positional args to accepting `HeartbeatPayload`
- `protocol`: Spec documents the flat JSON wire format and backward compatibility guarantee

## Impact

- `internal/protocol/message.go` — no struct changes, just documenting the contract
- `internal/server/registry.go` — `Update()` signature changes, body copies from payload struct
- `internal/server/server.go` — `handleHeartbeat()` simplified to pass payload directly
