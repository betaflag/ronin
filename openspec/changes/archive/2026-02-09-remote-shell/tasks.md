## 1. Protocol Messages

- [x] 1.1 Add `TypeShellOpen`, `TypeShellReady`, `TypeShellClose` constants and `ShellOpenPayload`, `ShellReadyPayload`, `ShellClosePayload` structs to `internal/protocol/message.go`

## 2. Dependencies

- [x] 2.1 `go get github.com/gliderlabs/ssh github.com/aymanbagabas/go-pty/v2` and update `go.mod`/`go.sum`

## 3. Agent Shell

- [x] 3.1 Create `internal/agent/shell.go` with `openTunnel()`, embedded SSH server, PTY session handler, `defaultShell()`, and `deriveTunnelURL()`
- [x] 3.2 Add `writeMu sync.Mutex` to Agent struct and wrap WS writes in `internal/agent/agent.go`; handle `TypeShellOpen` in the message switch

## 4. Server Tunnel

- [x] 4.1 Create `internal/server/tunnel.go` with `Tunnel`, `TunnelManager`, `Open()`, `RegisterAgentWS()`, `Close()`, `GetByAgent()`, and TCP-WS bridge logic
- [x] 4.2 Wire tunnel manager into `internal/server/server.go`: init `TunnelManager` in `New()`, add `/ws/tunnel` handler, add `OpenShell()` method, handle `TypeShellReady` in message switch, close tunnel on agent disconnect

## 5. TUI Integration

- [x] 5.1 Add `HackingOK`, `HackingActive`, `HackingCommand`, `AccessGranted` styles to `internal/tui/styles.go`
- [x] 5.2 Create `internal/tui/hacking.go` with multi-phase animation rendering (`renderHacking()`)
- [x] 5.3 Update `internal/tui/app.go`: add `viewHacking` state, `shellReadyMsg`, hacking fields, `s` key handler, animation tick handler, and `View()` case for hacking view
- [x] 5.4 Update `cmd/ronin/main.go`: add `openShell` callback and pass it to `tui.NewModel()`

## 6. Build Verification

- [x] 6.1 Run `make build-all` and verify all targets compile cleanly
