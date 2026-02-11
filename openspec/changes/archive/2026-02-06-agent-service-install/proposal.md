## Why

The agent binary currently requires manual execution with CLI flags (`--server wss://...`). For a ~50 device fleet, agents need to start at boot and survive reboots without manual intervention. A self-install command lets team members run a single command to register the agent as a system service.

## What Changes

- Add `ronin-agent install --server <url>` subcommand that registers the agent as a system-level service using `kardianos/service`
- Add `ronin-agent uninstall` subcommand that removes the service and cleans up config
- Add a JSON config file at a platform-standard path so the service can start without CLI flags
- Agent reads config from file when no `--server` flag is provided
- Agent runs as a system-level daemon (root on macOS, SYSTEM on Windows) to enable future shell/file access
- Add `kardianos/service` dependency

## Capabilities

### New Capabilities
- `agent-service`: Service install/uninstall lifecycle using kardianos/service, platform-specific config file locations
- `agent-config`: JSON config file at system-standard paths, flag-or-config resolution

### Modified Capabilities
- `agent-core`: CLI flags change — `--server` is no longer required when a config file exists. Subcommands `install` and `uninstall` added before flag parsing.

## Impact

- **Code**: `cmd/ronin-agent/main.go` (subcommand routing, config loading), new `internal/agent/service.go` and `internal/agent/config.go`
- **Dependencies**: Add `github.com/kardianos/service`
- **Platforms**: macOS (launchd), Windows (Windows Service via SCM)
- **Permissions**: `install`/`uninstall` require elevated privileges (sudo / admin)
