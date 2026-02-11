## ADDED Requirements

### Requirement: Receive and apply update (push)
When the agent receives an `update.start` message followed by a binary WebSocket frame, it SHALL apply the binary using `minio/selfupdate` and exit with code 0. The service manager will restart the agent with the new binary.

#### Scenario: Successful push update
- **WHEN** the agent receives an `update.start` signal followed by a binary frame
- **THEN** it SHALL apply the update using `selfupdate.Apply()`, log the update, and call `os.Exit(0)`

#### Scenario: Apply failure
- **WHEN** the agent cannot apply the binary (permissions, disk full, etc.)
- **THEN** it SHALL log the error and continue running the current version (not crash or exit)

### Requirement: Request update from server (pull)
The agent SHALL support a one-shot update flow: connect to the server, send an `update.request` envelope with its current version, and wait for either `update.start` + binary frame (update available) or `update.none` (already up to date).

#### Scenario: Newer version available
- **WHEN** the agent sends `update.request` and the server has a newer binary
- **THEN** the server SHALL respond with `update.start` + binary frame, and the agent SHALL apply it and exit

#### Scenario: Already up to date
- **WHEN** the agent sends `update.request` and is already on the latest version
- **THEN** the server SHALL respond with `update.none` and the agent SHALL print "Already up to date" and exit

#### Scenario: No config file
- **WHEN** `ronin-agent update` is run without a config file and no `--server` flag
- **THEN** the agent SHALL print an error and exit
