## 1. Protocol

- [x] 1.1 Add `OSVersion`, `PlatformName`, `ModelID`, `ModelName`, `Manufacturer` fields to `HeartbeatPayload` in `internal/protocol/message.go`

## 2. Agent device info collection

- [x] 2.1 Add `CollectDeviceInfo()` function in `internal/agent/sysinfo.go` that calls `gopsutil host.Info()` for OS version/platform and runs platform-specific commands for hardware model
- [x] 2.2 Add macOS hardware detection: parse `system_profiler SPHardwareDataType` output for Model Name, Model Identifier, and Chip
- [x] 2.3 Add Windows hardware detection: parse `wmic computersystem get manufacturer,model /format:list` output
- [x] 2.4 Add Linux hardware detection: read `/sys/class/dmi/id/product_name` and `/sys/class/dmi/id/sys_vendor`
- [x] 2.5 Cache device info at startup and merge into `CollectSysInfo()` heartbeat payload

## 3. Server registry

- [x] 3.1 Add `OSVersion`, `PlatformName`, `ModelID`, `ModelName`, `Manufacturer` fields to `AgentInfo` in `internal/server/registry.go`
- [x] 3.2 Update `Registry.Update()` to accept and store the new device fields

## 4. Detail view

- [x] 4.1 Update `renderDetail()` in `internal/tui/detail.go` to display `platform_name` instead of raw `os` in the OS field
- [x] 4.2 Add "Device:" line to `renderDetail()` showing model_name (or manufacturer + model_id fallback), omitted when all device fields are empty

## 5. Server message handling

- [x] 5.1 Update heartbeat handler in `internal/server/server.go` to extract new fields from payload and pass them to `Registry.Update()`

## 6. Verification

- [x] 6.1 Build and run agent + server locally, verify device info appears in detail view
