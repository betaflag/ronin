## 1. Server lifecycle

- [x] 1.1 Change `Server.Start()` signature to `Start(ctx context.Context) error` in `internal/server/server.go`
- [x] 1.2 Pass `ctx` to `offlineDetector` and add `case <-ctx.Done(): return` to its ticker select loop
- [x] 1.3 Filter `http.ErrServerClosed` in `Start` — return `nil` for that case, propagate other errors

## 2. Server binary coordination

- [x] 2.1 Add `signal.NotifyContext` for SIGINT/SIGTERM in `cmd/ronin/main.go`
- [x] 2.2 Start `srv.Start(ctx)` in a goroutine that sends its return value to an `errCh` channel
- [x] 2.3 Add watcher goroutine: select on `ctx.Done()` or `errCh`, then call `p.Quit()`
- [x] 2.4 Keep `srv.Shutdown()` after `p.Run()` returns (TUI exits first, then cleanup)
- [x] 2.5 Remove `log.Fatalf` from the server goroutine (errors flow through `errCh` now)

## 3. Agent direct mode

- [x] 3.1 Replace `context.Background()` with `signal.NotifyContext` in `cmd/ronin-agent/main.go` direct-mode path

## 4. Verification

- [x] 4.1 `make build-all` compiles both binaries
- [x] 4.2 Run server binary, send SIGTERM — verify TUI exits cleanly and terminal is restored
- [x] 4.3 Run server binary on an already-occupied port — verify it exits with an error message instead of a silent TUI
