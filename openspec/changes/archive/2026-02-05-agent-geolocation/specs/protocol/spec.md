## MODIFIED Requirements

### Requirement: Heartbeat message type
The system SHALL define a `heartbeat` message type with a payload containing:
- `hostname` (string)
- `os` (string): Operating system (e.g., "windows", "darwin")
- `arch` (string): Architecture (e.g., "amd64", "arm64")
- `ip` (string): Primary local IP address
- `public_ip` (string): Public/external IP address
- `city` (string): City name from geo-IP lookup
- `country` (string): Two-letter country code from geo-IP lookup
- `cpu_pct` (float64): Current CPU usage percentage
- `mem_pct` (float64): Current memory usage percentage
- `disk_pct` (float64): Current disk usage percentage
- `uptime_secs` (int64): System uptime in seconds

#### Scenario: Agent sends heartbeat
- **WHEN** the agent sends a heartbeat message
- **THEN** the envelope `type` SHALL be `"heartbeat"` and the payload SHALL contain all required fields including geo fields
