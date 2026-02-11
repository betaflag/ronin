## 1. Dependencies

- [x] 1.1 Add `github.com/minio/selfupdate` to go.mod

## 2. Protocol

- [x] 2.1 Add `TypeUpdateStart`, `TypeUpdateRequest`, `TypeUpdateNone` constants to `internal/protocol/message.go`
- [x] 2.2 Add `Version` field to `HeartbeatPayload` struct
- [x] 2.3 Add `UpdateRequestPayload` struct with `Version` field

## 3. Version Injection

- [x] 3.1 Add `var Version = "dev"` to `cmd/ronin-agent/main.go`, pass it to `agent.New()`
- [x] 3.2 Update `Agent` struct and `New()` to accept and store version; include it in `sendHeartbeat()`
- [x] 3.3 Update Makefile build targets to inject version via `-ldflags "-X main.Version=$(VERSION)"`

## 4. Server-Side Send

- [x] 4.1 Add `AgentInfo.Version` field to `internal/server/registry.go`; copy from heartbeat payload in `Update()`
- [x] 4.2 Add `Registry.Send(id string, msgType int, data []byte) error` method — writes to the agent's stored conn
- [x] 4.3 Add `PushUpdate(agentID string, binaryPath string) error` in `internal/server/server.go` — reads file, sends `update.start` envelope then binary frame
- [x] 4.4 Add `handleUpdateRequest(agentID string, env *protocol.Envelope)` in server — compares version, sends binary or `update.none`

## 5. Agent Read Loop

- [x] 5.1 Refactor `runSession` in `internal/agent/agent.go` — add a read goroutine that reads from the WS conn and sends `(messageType int, data []byte)` pairs to a channel. Session loop selects on ticker, context, and incoming channel.
- [x] 5.2 Dispatch incoming messages: for text messages, unmarshal as Envelope and switch on type. For `update.start`, set a flag to expect binary on next read.

## 6. Agent Update Handler

- [x] 6.1 Create `internal/agent/update.go` — `ApplyUpdate(binary []byte) error` using `minio/selfupdate`. On success, logs and calls `os.Exit(0)`. On failure, returns error.

## 7. Agent Pull Update

- [x] 7.1 Add `update` case to subcommand routing in `cmd/ronin-agent/main.go` — reads config for server URL, calls `agent.RequestUpdate()`
- [x] 7.2 Create `agent.RequestUpdate(serverURL string, version string)` — connects to server, sends `update.request` with version, waits for `update.start`+binary or `update.none`, applies if available

## 8. TUI

- [x] 8.1 Add version display to detail view header in `internal/tui/detail.go`
- [x] 8.2 Add `u` keybind in detail view (`internal/tui/app.go`) — calls server's `PushUpdate` for the selected agent. Wire via callback like dismiss.
- [x] 8.3 Update detail view footer to include `[u] Update`

## 9. Verify

- [x] 9.1 Build both binaries and confirm no compilation errors
