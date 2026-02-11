## 1. Dependencies

- [x] 1.1 Add `github.com/kardianos/service` to go.mod

## 2. Config File

- [x] 2.1 Create `internal/agent/config.go` — `Config` struct (Server, Interval), `LoadConfig()` reads from platform path, `WriteConfig()` writes to platform path, `ConfigPath()` returns OS-specific path
- [x] 2.2 Add config resolution to `cmd/ronin-agent/main.go` — when `--server` flag is empty, fall back to `LoadConfig()`; error if neither exists

## 3. Service Integration

- [x] 3.1 Create `internal/agent/service.go` — `program` struct implementing `kardianos/service.Interface` (Start/Stop), `ServiceConfig()` returning `*service.Config` with name, display name, and description
- [x] 3.2 Add `Install(serverURL string, interval time.Duration)` function — copies binary to platform install path, writes config file, calls `service.Install()` and `service.Start()`
- [x] 3.3 Add `Uninstall()` function — stops service, calls `service.Uninstall()`, deletes config file and installed binary

## 4. Subcommand Routing

- [x] 4.1 Refactor `cmd/ronin-agent/main.go` — check `os.Args[1]` for `install`/`uninstall` before `flag.Parse()`. Route to `Install()`/`Uninstall()`. Default to run mode with kardianos/service `Run()`.

## 5. Verify

- [x] 5.1 Build both binaries and confirm no compilation errors
