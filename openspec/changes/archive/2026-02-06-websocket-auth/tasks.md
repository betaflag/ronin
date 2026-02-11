## 1. Server-side auth

- [x] 1.1 Add `Token string` field to the `Server` struct in `internal/server/server.go`
- [x] 1.2 Add auth check at the top of `handleWS`: read `Authorization` header, compare with `crypto/subtle.ConstantTimeCompare`, return HTTP 401 if invalid. Skip check when `Token` is empty.
- [x] 1.3 Log warning at startup in `Server.Start()` when `Token` is empty: `WARNING: No --token set. Server is accepting unauthenticated connections.`

## 2. Server CLI flag

- [x] 2.1 Add `--token` flag parsing in `cmd/ronin/main.go` and pass the value to `server.New()` or set it on the `Server` struct before calling `Start()`

## 3. Agent config

- [x] 3.1 Add `Token string` field (json `"token,omitempty"`) to `Config` struct in `internal/agent/config.go`
- [x] 3.2 Add `Token string` field to `Agent` struct in `internal/agent/agent.go`, populated from config in `New()`

## 4. Agent WebSocket dial with auth header

- [x] 4.1 Update `Agent.Run()` in `internal/agent/agent.go` to pass `http.Header{"Authorization": {"Bearer " + token}}` to `websocket.DefaultDialer.Dial` when the token is non-empty
- [x] 4.2 Update `RequestUpdate()` in `internal/agent/pull.go` to pass the same `Authorization` header when dialing

## 5. Agent install flag

- [x] 5.1 Add `--token` flag to the `install` subcommand's `FlagSet` in `cmd/ronin-agent/main.go` and write it to `Config` via `WriteConfig`

## 6. Verify

- [x] 6.1 Build both binaries, start server with `--token`, confirm agent without token gets rejected
- [x] 6.2 Start server without `--token`, confirm warning is logged and agents connect normally
