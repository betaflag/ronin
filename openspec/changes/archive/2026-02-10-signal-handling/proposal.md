## Why

Neither binary handles OS signals (SIGINT/SIGTERM) properly. The server binary fires off `srv.Start()` in a goroutine with no error propagation — if the server crashes, the TUI keeps running against a dead backend. A raw SIGTERM bypasses bubbletea's quit flow entirely, leaving active WebSocket connections and SSH tunnels to die ungracefully. The agent in direct mode uses `context.Background()` with no cancellation, so Ctrl+C produces a TCP RST instead of a clean WebSocket close.

## What Changes

- Wire OS signal handling into both binaries using `signal.NotifyContext` to create a cancellable root context
- Propagate server startup errors to the TUI via an error channel so a port conflict or crash triggers a clean TUI exit
- Thread context through `server.Start()` and `offlineDetector()` so background goroutines stop on shutdown
- Add a watcher goroutine in the server binary that listens for signal OR server error, then tells the TUI to quit
- Agent direct mode: replace `context.Background()` with a signal-aware context

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `server`: `Start()` accepts a context parameter; `offlineDetector` respects context cancellation
- `agent-core`: `Run()` caller in direct mode provides a signal-cancellable context

## Impact

- `cmd/ronin/main.go` — rewritten main function with signal handling, error channel, watcher goroutine
- `cmd/ronin-agent/main.go` — direct-mode path uses `signal.NotifyContext`
- `internal/server/server.go` — `Start(ctx)` signature change, `offlineDetector(ctx)` gains `ctx.Done()` select branch
- No protocol changes, no new dependencies, no breaking changes for agents
