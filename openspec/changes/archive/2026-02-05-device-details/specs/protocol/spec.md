## MODIFIED Requirements

### Requirement: Heartbeat message type
The system SHALL define a `heartbeat` message type with a payload containing:
- `hostname` (string)
- `os` (string): Operating system (e.g., "windows", "darwin")
- `arch` (string): Architecture (e.g., "amd64", "arm64")
- `ip` (string): Primary local IP address
- `cpu_pct` (float64): Current CPU usage percentage
- `mem_pct` (float64): Current memory usage percentage
- `disk_pct` (float64): Current disk usage percentage
- `uptime_secs` (int64): System uptime in seconds
- `os_version` (string): OS version number (e.g., "15.2", "10.0.22631")
- `platform_name` (string): Human-readable OS name with version (e.g., "macOS 15.2", "Microsoft Windows 11 Pro")
- `model_id` (string): Hardware model identifier (e.g., "MacBookPro18,3", "Latitude 5540")
- `model_name` (string): Human-readable device model (e.g., "MacBook Pro (16-inch, 2021, M1 Pro)")
- `manufacturer` (string): Hardware manufacturer (e.g., "Apple Inc.", "Dell Inc.")

The new device fields SHALL be optional — an empty string is valid for any of them.

#### Scenario: Agent sends heartbeat with device info
- **WHEN** the agent sends a heartbeat message
- **THEN** the envelope `type` SHALL be `"heartbeat"` and the payload SHALL contain all metrics fields plus the device info fields (`os_version`, `platform_name`, `model_id`, `model_name`, `manufacturer`)

#### Scenario: Backward compatibility with older agents
- **WHEN** the server receives a heartbeat without the new device fields
- **THEN** the server SHALL treat missing fields as empty strings and process the heartbeat normally
