## ADDED Requirements

### Requirement: Device info collection at startup
The agent SHALL collect device identity information once at startup and cache it for the lifetime of the process. The collected information SHALL include: OS version, platform name, hardware model identifier, human-readable model name, and manufacturer.

#### Scenario: macOS device info
- **WHEN** the agent starts on macOS
- **THEN** it SHALL collect OS version from `gopsutil host.Info().PlatformVersion` (e.g., "15.2"), compose platform name as "macOS {version}", and collect hardware model via `system_profiler SPHardwareDataType` (model name, model identifier, chip info)

#### Scenario: Windows device info
- **WHEN** the agent starts on Windows
- **THEN** it SHALL collect OS version from `gopsutil host.Info().PlatformVersion`, use `host.Info().Platform` as platform name (e.g., "Microsoft Windows 11 Pro"), and collect hardware model and manufacturer via `wmic computersystem get manufacturer,model`

#### Scenario: Linux device info
- **WHEN** the agent starts on Linux
- **THEN** it SHALL collect OS version from `gopsutil host.Info().PlatformVersion`, compose platform name from `host.Info().Platform` and version, and read hardware model from `/sys/class/dmi/id/product_name` and manufacturer from `/sys/class/dmi/id/sys_vendor`

#### Scenario: Platform detection failure
- **WHEN** a platform-specific command fails or is unavailable (e.g., restricted permissions, VM, container)
- **THEN** the affected fields SHALL default to empty strings and the agent SHALL continue normally

### Requirement: Cached device info merged into heartbeat
The agent SHALL merge cached device info with live metrics when constructing each heartbeat payload. The device info fields SHALL be populated from the startup cache, not re-collected on each heartbeat.

#### Scenario: Heartbeat includes device info
- **WHEN** the agent sends a heartbeat
- **THEN** the payload SHALL include `os_version`, `platform_name`, `model_id`, `model_name`, and `manufacturer` fields alongside the existing metrics fields

#### Scenario: Startup collection is slow
- **WHEN** `system_profiler` or other platform commands take multiple seconds at startup
- **THEN** the first heartbeat SHALL still be sent immediately with whatever device info is available (empty strings if collection hasn't completed yet)
