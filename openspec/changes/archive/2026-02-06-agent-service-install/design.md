## Context

The agent binary requires manual execution with `--server` flag on every boot. For a ~50 device fleet, team members need a one-command install that registers the agent as a persistent system service. The agent currently takes all configuration via CLI flags.

## Goals / Non-Goals

**Goals:**
- `ronin-agent install --server <url>` registers agent as system service (macOS launchd, Windows SCM)
- `ronin-agent uninstall` cleanly removes service and config
- Agent reads server URL from config file when running as a service (no flags needed)
- Runs as root/SYSTEM for future shell and file access capabilities

**Non-Goals:**
- Linux support (not in the fleet)
- Auto-update (separate change)
- Config file editing commands (edit the JSON file directly)
- GUI installer

## Decisions

### Use `kardianos/service` for service lifecycle
**Rationale**: De-facto standard Go library for cross-platform service management. Handles launchd plist generation (macOS) and Windows Service registration (SCM) behind a single `Install()`/`Uninstall()` API. No need to template platform config files ourselves.

**Alternative**: Hand-roll with `launchctl`/`schtasks` shell-outs. More code, more platform edge cases, no benefit.

### JSON config file at platform-standard paths
**Rationale**: Go has built-in JSON support, no extra dependencies. Platform paths follow OS conventions.

- macOS: `/etc/ronin-agent/config.json`
- Windows: `C:\ProgramData\ronin-agent\config.json`

Config is minimal: `{ "server": "wss://...", "interval": "30s" }`. The `interval` field is optional (defaults to 30s).

**Alternative**: TOML/YAML — adds dependency for no benefit at this scale.

### Subcommand routing before flag parsing
**Rationale**: `os.Args[1]` is checked for `install` or `uninstall` before `flag.Parse()` runs. This avoids conflicts between subcommand verbs and the existing `--server` flag requirement. When no subcommand is present, existing flag behavior is preserved.

```
ronin-agent install --server wss://...   → install mode
ronin-agent uninstall                    → uninstall mode
ronin-agent                              → run mode (config file)
ronin-agent --server wss://...           → run mode (flag override)
```

### Config resolution: flags override config file
**Rationale**: When running interactively for testing, `--server` flag takes precedence. When running as a service (no flags), config file is read. If neither exists, the agent errors with a clear message.

Resolution order: CLI flags → config file → error.

### Install copies binary to system path
**Rationale**: The install command copies the running binary to a well-known system path so the service always points to a stable location regardless of where the user downloaded the binary.

- macOS: `/usr/local/bin/ronin-agent`
- Windows: `C:\Program Files\ronin-agent\ronin-agent.exe`

### Service configured with auto-restart
**Rationale**: `kardianos/service` supports `OnFailure: "restart"` options. This ensures the agent comes back after crashes and — critically — enables the future auto-update flow (write new binary, exit, service manager restarts with new binary).

## Risks / Trade-offs

- [Elevated privileges required] → Install/uninstall print a clear error if not running as root/admin. The agent itself also runs elevated.
- [Config file left on uninstall] → `uninstall` removes service registration AND deletes the config file and directory. Binary at the install path is also removed.
- [kardianos/service dependency] → Well-maintained (4k+ stars), small surface area. Worth the dependency vs hand-rolling.
