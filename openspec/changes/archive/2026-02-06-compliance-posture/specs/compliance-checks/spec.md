## ADDED Requirements

### Requirement: Instant compliance checks
The agent SHALL collect firewall status and disk encryption status on every heartbeat. These checks SHALL use platform-specific implementations via Go build tags.

#### Scenario: macOS firewall check
- **WHEN** the agent collects compliance on macOS
- **THEN** it SHALL run `defaults read /Library/Preferences/com.apple.alf globalstate` and report firewall as ON if the value is >= 1

#### Scenario: macOS disk encryption check
- **WHEN** the agent collects compliance on macOS
- **THEN** it SHALL run `fdesetup status` and report disk encrypted as true if the output contains "FileVault is On"

#### Scenario: Windows firewall check
- **WHEN** the agent collects compliance on Windows
- **THEN** it SHALL run `netsh advfirewall show allprofiles state` and report firewall as ON if all profiles show "ON"

#### Scenario: Windows disk encryption check
- **WHEN** the agent collects compliance on Windows
- **THEN** it SHALL run `manage-bde -status C:` and report disk encrypted as true if "Protection Status" shows "Protection On"

#### Scenario: Check command fails
- **WHEN** a compliance check command fails (permissions, missing tool)
- **THEN** the agent SHALL default to false for that check and continue normally

### Requirement: Daily pending updates scan
The agent SHALL check for pending OS updates using a cached daily scan, modeled on the GeoCache pattern. The scan SHALL run immediately on startup (in a background goroutine) and refresh every 24 hours. The result SHALL be exposed via a thread-safe `Get()` method.

#### Scenario: macOS pending updates
- **WHEN** the daily scan runs on macOS
- **THEN** it SHALL execute `softwareupdate -l` and count the number of available updates

#### Scenario: Windows pending updates
- **WHEN** the daily scan runs on Windows
- **THEN** it SHALL query the Windows Update API for the count of installable updates not yet installed

#### Scenario: Not yet scanned
- **WHEN** the first daily scan has not yet completed
- **THEN** the pending updates count SHALL be -1

#### Scenario: Scan completes
- **WHEN** a daily scan completes successfully
- **THEN** the cached count SHALL be updated and the scan timestamp SHALL be recorded

#### Scenario: Scan fails
- **WHEN** the daily scan command fails
- **THEN** the cached count SHALL remain at its previous value (or -1 if never scanned)

### Requirement: Compliance data struct
The agent SHALL define a `ComplianceInfo` struct containing: `FirewallOn bool`, `DiskEncrypted bool`, `PendingUpdates int`, `ScannedAt time.Time`. The instant checks SHALL populate FirewallOn and DiskEncrypted. The daily scan cache SHALL populate PendingUpdates and ScannedAt.

#### Scenario: Compliance info merged into heartbeat
- **WHEN** the agent constructs a heartbeat payload
- **THEN** it SHALL merge the instant compliance checks and the cached daily scan result into the payload
