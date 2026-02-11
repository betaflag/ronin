## ADDED Requirements

### Requirement: Service install
The agent binary SHALL support an `install` subcommand that registers it as a system-level service. The install command SHALL accept a `--server` flag (required) and an `--interval` flag (optional, default 30s). It SHALL copy the running binary to the platform install path, write a config file, and register the service using `kardianos/service`.

#### Scenario: Install on macOS
- **WHEN** the user runs `sudo ronin-agent install --server wss://example.com/ws`
- **THEN** the agent SHALL copy itself to `/usr/local/bin/ronin-agent`, write config to `/etc/ronin-agent/config.json`, register a launchd daemon, and start the service

#### Scenario: Install on Windows
- **WHEN** the user runs `ronin-agent install --server wss://example.com/ws` as administrator
- **THEN** the agent SHALL copy itself to `C:\Program Files\ronin-agent\ronin-agent.exe`, write config to `C:\ProgramData\ronin-agent\config.json`, register a Windows Service, and start the service

#### Scenario: Install without elevated privileges
- **WHEN** the user runs `ronin-agent install` without root/admin
- **THEN** the command SHALL print an error message and exit with a non-zero code

#### Scenario: Install without --server flag
- **WHEN** the user runs `ronin-agent install` without `--server`
- **THEN** the command SHALL print a usage message and exit with a non-zero code

### Requirement: Service uninstall
The agent binary SHALL support an `uninstall` subcommand that stops the service, removes the service registration, deletes the config file, and removes the installed binary.

#### Scenario: Uninstall on macOS
- **WHEN** the user runs `sudo ronin-agent uninstall`
- **THEN** the agent SHALL stop the service, unregister the launchd daemon, delete `/etc/ronin-agent/config.json`, and delete `/usr/local/bin/ronin-agent`

#### Scenario: Uninstall on Windows
- **WHEN** the user runs `ronin-agent uninstall` as administrator
- **THEN** the agent SHALL stop the service, unregister the Windows Service, delete `C:\ProgramData\ronin-agent\config.json`, and delete the installed binary

#### Scenario: Uninstall without elevated privileges
- **WHEN** the user runs `ronin-agent uninstall` without root/admin
- **THEN** the command SHALL print an error message and exit with a non-zero code

### Requirement: Service auto-restart
The service registration SHALL configure automatic restart on failure. When the agent process exits (crash or intentional), the service manager SHALL restart it.

#### Scenario: Agent crashes
- **WHEN** the agent process exits unexpectedly
- **THEN** the service manager SHALL restart the agent automatically

#### Scenario: Agent exits cleanly
- **WHEN** the agent process exits with code 0 (e.g., after an update)
- **THEN** the service manager SHALL restart the agent automatically

### Requirement: kardianos/service integration
The agent SHALL implement the `kardianos/service.Interface` (Start/Stop methods). The `Start` method SHALL launch the agent run loop in a goroutine. The `Stop` method SHALL cancel the agent's context for graceful shutdown.

#### Scenario: Service starts
- **WHEN** the service manager starts the agent
- **THEN** the agent SHALL begin its connection and heartbeat loop

#### Scenario: Service stops
- **WHEN** the service manager sends a stop signal
- **THEN** the agent SHALL gracefully close the WebSocket connection and exit
