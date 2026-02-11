## MODIFIED Requirements

### Requirement: Heartbeat loop
The agent SHALL send a heartbeat message every 30 seconds (configurable via `--interval` flag). The heartbeat payload SHALL include: hostname, os, arch, ip, cpu_pct, mem_pct, disk_pct, uptime_secs, version, firewall_on, disk_encrypted, pending_updates, and compliance_ts. The session loop SHALL also process incoming messages from the read loop goroutine.

#### Scenario: Periodic heartbeat
- **WHEN** the agent is connected
- **THEN** it SHALL send a heartbeat message at the configured interval

#### Scenario: First heartbeat on connect
- **WHEN** the agent establishes a WebSocket connection
- **THEN** it SHALL send a heartbeat immediately (not wait for the first interval)

#### Scenario: Heartbeat includes compliance data
- **WHEN** the agent sends a heartbeat
- **THEN** the payload SHALL include instant compliance checks (firewall_on, disk_encrypted) and cached daily scan results (pending_updates, compliance_ts)

#### Scenario: Incoming message during session
- **WHEN** the read loop delivers a message from the server
- **THEN** the session loop SHALL dispatch it by type (e.g., `update.start` triggers the update handler)
