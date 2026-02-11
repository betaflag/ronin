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
- `version` (string): Agent software version (e.g., "0.1.0")
- `firewall_on` (bool): Whether the OS firewall is enabled
- `disk_encrypted` (bool): Whether disk encryption is enabled (FileVault / BitLocker)
- `pending_updates` (int): Number of pending OS updates (-1 = not yet scanned)
- `compliance_ts` (string): ISO 8601 timestamp of the last update scan (empty if not yet scanned)

The device, version, and compliance fields SHALL be optional — zero values are valid.

#### Scenario: Agent sends heartbeat with compliance data
- **WHEN** the agent sends a heartbeat message
- **THEN** the envelope `type` SHALL be `"heartbeat"` and the payload SHALL contain all metrics fields plus compliance fields (`firewall_on`, `disk_encrypted`, `pending_updates`, `compliance_ts`)

#### Scenario: Agent sends heartbeat with version
- **WHEN** the agent sends a heartbeat message
- **THEN** the payload SHALL include a `version` field with the agent's build version

#### Scenario: Backward compatibility with older agents
- **WHEN** the server receives a heartbeat without the compliance fields
- **THEN** the server SHALL treat missing bool fields as false, missing int fields as 0, and process the heartbeat normally
