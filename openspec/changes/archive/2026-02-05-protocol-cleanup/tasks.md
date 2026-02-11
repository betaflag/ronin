## 1. Registry Update Signature

- [x] 1.1 Change `Registry.Update()` in `internal/server/registry.go` to accept `(id string, hb protocol.HeartbeatPayload)` instead of 17 positional args. Map payload fields to AgentInfo fields in the body.
- [x] 1.2 Update `handleHeartbeat()` in `internal/server/server.go` to pass the parsed `HeartbeatPayload` directly to `Registry.Update()`

## 2. Verify

- [x] 2.1 Build both binaries and confirm no compilation errors
