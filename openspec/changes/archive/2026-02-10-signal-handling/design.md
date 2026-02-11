## Context

The server binary (`cmd/ronin`) starts the WebSocket server in a fire-and-forget goroutine, then blocks on the bubbletea TUI. There is no signal handler, no error propagation from the server goroutine, and no context threading. The agent binary in direct mode (flags provided) calls `a.Run(context.Background())` — that context is never cancelled. Service mode already handles signals correctly via `kardianos/service`.

## Goals / Non-Goals

**Goals:**
- Clean shutdown of both binaries on SIGINT/SIGTERM
- Server startup errors propagate to the TUI (e.g., port conflict)
- Background goroutines (offlineDetector) respect context cancellation
- TUI restores terminal state before process exits in all scenarios

**Non-Goals:**
- Graceful drain of in-flight WebSocket messages (just close connections)
- Timeout tuning for tunnel teardown (existing 3s httpSrv.Shutdown timeout is fine)
- Changes to service mode (already works correctly)

## Decisions

### 1. Root context from `signal.NotifyContext`

Both binaries create a root context via `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`. This is the standard Go pattern and requires no new dependencies.

**Alternative**: Manual `signal.Notify` + channel. More boilerplate for no benefit.

### 2. Server binary coordination: watcher goroutine

A single watcher goroutine selects on context cancellation OR server error channel. Either event calls `p.Quit()` to ask the TUI to exit cleanly. After `p.Run()` returns (terminal restored), `srv.Shutdown()` runs.

```
signal.NotifyContext ──→ ctx
                          │
              ┌───────────┼────────────┐
              ▼           ▼            ▼
          srv.Start    watcher      p.Run()
          errCh ──→  select {       (blocks)
                     case <-ctx:       │
                     case <-errCh:     │
                     } → p.Quit() ─────┘
                                       │
                                  srv.Shutdown()
```

The TUI always exits first, ensuring the terminal is restored before any cleanup logging or connection teardown.

**Alternative**: Have the TUI poll the context directly. This would require a new `tea.Msg` type and a polling command in the bubbletea model — more invasive for the same result.

### 3. `Server.Start(ctx)` signature change

`Start` accepts a `context.Context`. It passes the context to `offlineDetector`, which adds a `case <-ctx.Done(): return` branch to its ticker loop. The HTTP server is shut down separately in `Shutdown()` (not via the context) because the TUI needs to exit first.

### 4. Agent direct mode: mirror service mode

Replace `context.Background()` with a signal-aware context. This is a 3-line change. The existing `Run(ctx)` method already respects `ctx.Done()` throughout.

## Risks / Trade-offs

- **TUI might not process `p.Quit()` immediately** if it's blocked waiting on a channel. In practice, bubbletea's event loop is responsive, and the `Quit` message is injected via `p.Send()` which is non-blocking. Low risk.
- **`log.Fatalf` in the server goroutine currently calls `os.Exit`**, which would bypass the watcher. Changing it to return the error via `errCh` fixes this — but if `ListenAndServe` returns a non-fatal error (e.g., `http.ErrServerClosed` during shutdown), we must not treat it as a crash. Filter `ErrServerClosed` in the watcher.
