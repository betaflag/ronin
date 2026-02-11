## Why

The agent currently reports only `runtime.GOOS` (e.g., "darwin") and `runtime.GOARCH` (e.g., "arm64") — not enough to distinguish a 2019 iMac from a 2024 MacBook Air. For fleet management, operators need richer device identity: OS version, device model, and manufacturer, visible in the agent detail view.

## What Changes

- Agent collects richer device info at startup using `gopsutil/v3 host.Info()` (OS version, platform name) plus platform-specific calls for hardware model (`sysctl hw.model` on macOS, WMI on Windows, DMI on Linux)
- Heartbeat payload gains new fields: `os_version`, `platform_name`, `model_id`, `model_name`, `manufacturer`
- Server-side `AgentInfo` stores the new fields from heartbeats
- Agent detail view displays device information section (OS version, device model, manufacturer)

## Capabilities

### New Capabilities
- `device-info`: Agent-side collection of device details (OS version, hardware model, manufacturer) using gopsutil and platform-specific calls

### Modified Capabilities
- `protocol`: Heartbeat payload adds `os_version`, `platform_name`, `model_id`, `model_name`, `manufacturer` fields
- `server`: AgentInfo struct and Registry.Update store and propagate the new device fields
- `agent-detail-view`: Detail view renders a device information section with the new fields

## Impact

- `internal/protocol/message.go` — HeartbeatPayload struct gains 5 fields
- `internal/agent/sysinfo.go` — CollectSysInfo populates new fields; new platform-specific device collection logic
- `internal/server/registry.go` — AgentInfo struct and Update method gain new fields
- `internal/tui/detail.go` — renderDetail displays device info section
- No new dependencies (gopsutil already provides `host.Info()`; platform-specific calls use `os/exec` or `syscall`)
- No breaking changes — new fields are additive, older agents simply send empty strings
