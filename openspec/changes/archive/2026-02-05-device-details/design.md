## Context

The agent currently reports `runtime.GOOS` ("darwin"/"windows") and `runtime.GOARCH` ("arm64"/"amd64") — this tells you the platform but nothing about the actual device. For a fleet management tool, operators need to know what hardware they're managing: "macOS 15.2 Sequoia on a MacBook Pro (16-inch, 2021)" vs just "darwin arm64".

`gopsutil/v3` already provides `host.Info()` which returns OS version, platform name, and kernel version cross-platform. Hardware model info (device model, manufacturer) requires platform-specific calls that gopsutil doesn't cover.

## Goals / Non-Goals

**Goals:**
- Collect OS version and platform name using gopsutil (cross-platform, zero effort)
- Collect hardware model and manufacturer using platform-specific calls (macOS, Windows, Linux)
- Display device info in the agent detail view
- Keep backward compatibility — older agents that don't send new fields just show blanks

**Non-Goals:**
- Friendly model name lookup tables (e.g., mapping "Mac14,2" → "MacBook Air (M2, 2022)") — the raw model identifier or system_profiler output is sufficient
- Extracting manufacture year as a separate field — if it's in the model name (e.g., system_profiler on macOS includes it), great; otherwise skip
- Displaying device info on the dashboard table — this is detail-view only
- Serial number collection — privacy concern, not needed

## Decisions

### 1. Extend heartbeat payload (not a new message type)

Add the new fields directly to `HeartbeatPayload`. The data is static but the protocol stays simple — no new message type, no special "register" flow, no on-demand request/response. For 50 agents sending ~100 extra bytes every 30s, the overhead is negligible.

**Alternative considered:** A `register` message sent once on connect. Cleaner separation but adds protocol complexity (new type, handling reconnects, ensuring the server has the data before the user opens detail view). Not worth it for this scale.

### 2. Collect device info once at agent startup, reuse in every heartbeat

Call `host.Info()` and platform-specific commands once at agent initialization. Cache the results in a struct. `CollectSysInfo()` merges cached device info with live metrics on each heartbeat. This avoids shelling out to `system_profiler` or `wmic` every 30 seconds.

### 3. Platform-specific hardware detection via `os/exec`

For hardware model/manufacturer, shell out to platform tools:

| Platform | Command | Extracts |
|---|---|---|
| macOS | `system_profiler SPHardwareDataType` | Model Name ("MacBook Pro"), Model Identifier ("MacBookPro18,3"), Chip |
| Windows | `wmic computersystem get manufacturer,model /format:list` | Manufacturer ("Dell Inc."), Model ("Latitude 5540") |
| Linux | Read `/sys/class/dmi/id/product_name` and `sys_vendor` | Model, Manufacturer |

**Alternative considered:** Using a Go library like `ghw` for hardware detection. Adds a dependency for something achievable with simple exec calls that run once. Not worth it.

### 4. New fields in HeartbeatPayload

```
os_version    string  — "15.2" / "10.0.22631" (from gopsutil PlatformVersion)
platform_name string  — "macOS 15.2 Sequoia" / "Windows 11 Pro" (composed from gopsutil fields)
model_id      string  — "MacBookPro18,3" / "Latitude 5540" (raw identifier)
model_name    string  — "MacBook Pro (16-inch, 2021, M1 Pro)" / "Dell Inc. Latitude 5540" (human-readable)
manufacturer  string  — "Apple Inc." / "Dell Inc." / "LENOVO"
```

On macOS, `platform_name` is composed as "macOS {version}" (gopsutil `Platform` returns "darwin", so we use "macOS" + `PlatformVersion`). On Windows, gopsutil `Platform` already returns something like "Microsoft Windows 11 Pro".

### 5. Detail view layout

Add a "Device" line to the existing info header block, between the location line and the status line:

```
  OS: macOS 15.2                Arch: arm64     IP: 192.168.1.22
  Public IP: 203.0.113.42      Location: Sydney, AU
  Device: MacBook Pro (16-inch, 2021, M1 Pro)
  Status: ● online              Uptime: 14d 3h
```

If `model_name` is empty (platform detection failed or unsupported OS), the Device line shows `model_id`. If both are empty, the line is omitted.

## Risks / Trade-offs

- **`system_profiler` is slow (~2s on macOS)** → Collected once at startup and cached. No impact on heartbeat loop timing.
- **`wmic` is deprecated on modern Windows** → Still works on all current Windows versions. Could migrate to PowerShell `Get-CimInstance` later if needed.
- **Platform detection may fail (restricted permissions, VMs, containers)** → Fields default to empty strings. The detail view gracefully omits the Device line. No heartbeat disruption.
- **Redundant data in every heartbeat** → Acceptable for 50 agents. Simplicity of a single message type outweighs the ~100 bytes/message overhead.
