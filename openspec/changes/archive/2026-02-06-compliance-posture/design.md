## Context

Ronin collects performance metrics (CPU, MEM, DISK) but no security posture data. For SOC2/ISO27001 compliance, the administrator needs to know whether each device has OS updates current, disk encryption enabled, and firewall active. The agent already has a pattern for slow-refresh cached data (GeoCache) that we can reuse.

## Goals / Non-Goals

**Goals:**
- Collect firewall status, disk encryption status, and pending OS updates count from each agent
- Display compliance status in the detail view and fleet table
- Support macOS and Windows with platform-specific implementations

**Non-Goals:**
- Antivirus detection (future work)
- Screen lock / password policy checks (future work)
- Historical compliance tracking or compliance reports
- Compliance alerting or notifications

## Decisions

### 1. Two-tier collection cadence

Firewall and disk encryption are instant local syscalls — collect them every heartbeat alongside CPU/MEM/DISK. Pending updates requires a network call (`softwareupdate -l` on macOS, Windows Update API on Windows) that can take 10-30 seconds — cache it with a daily refresh, modeled on the existing `GeoCache` pattern.

**Alternative considered:** Single cadence for all checks. Rejected because blocking heartbeats for 30s on a daily update check would cause the agent to appear offline.

### 2. ComplianceScanCache for pending updates

New `ComplianceScanCache` struct (same pattern as `GeoCache`): runs the slow check immediately on startup in a goroutine, then every 24 hours. Exposes a thread-safe `Get()` returning the cached result. The initial scan runs in the background — heartbeats start immediately with `pending_updates: -1` (not yet scanned) until the first scan completes.

### 3. Flat fields on HeartbeatPayload

Add compliance fields directly to the existing `HeartbeatPayload` struct rather than nesting. This matches the existing flat structure and the backward-compatible wire format spec — old servers ignore unknown fields, new servers zero-fill missing fields.

New fields:
- `firewall_on` (bool) — JSON `"firewall_on"`
- `disk_encrypted` (bool) — JSON `"disk_encrypted"`
- `pending_updates` (int) — JSON `"pending_updates"` (-1 = not yet scanned, 0+ = count)
- `compliance_ts` (string) — JSON `"compliance_ts"` ISO 8601 timestamp of last update scan

### 4. Platform-specific compliance collection via build tags

Use Go build tags (`compliance_darwin.go`, `compliance_windows.go`, `compliance_other.go`) like the existing `device_*.go` pattern. Each implements:
- `checkFirewall() bool`
- `checkDiskEncryption() bool`
- `checkPendingUpdates() (int, error)` — the slow one

**macOS:**
- Firewall: `defaults read /Library/Preferences/com.apple.alf globalstate` (0=off, 1+=on)
- Encryption: `fdesetup status` → parse "FileVault is On"
- Updates: `softwareupdate -l` → count non-empty lines matching "* Label:"

**Windows:**
- Firewall: `netsh advfirewall show allprofiles state` → check for "ON"
- Encryption: `manage-bde -status C:` → parse "Protection Status: Protection On"
- Updates: PowerShell `(New-Object -ComObject Microsoft.Update.Session).CreateUpdateSearcher().Search("IsInstalled=0").Updates.Count`

### 5. Combined compliance indicator in fleet table

Single `CMP` column in the fleet table:
- `●` green: all checks pass (firewall on, encrypted, 0 pending updates)
- `▲` yellow: at least one check fails
- `—` dim: offline or pending_updates == -1 (not yet scanned)

This avoids widening the table too much. Full details are in the detail view compliance panel.

### 6. Compliance panel in detail view

New bordered panel between Resources and footer:
```
╠══ Compliance ═════════════════════════════════════════╣
║  Updates:     ● 0 pending               (scanned 3h) ║
║  Encryption:  ● ON                                    ║
║  Firewall:    ● ON                                    ║
```

Each line shows `●` green when compliant, `▲` yellow when not. Updates line shows relative time since last scan. If `pending_updates == -1`, show `… scanning`.

## Risks / Trade-offs

- **[Elevated permissions]** → `fdesetup status` and `manage-bde` may require admin/root. If the command fails, default to "unknown" and display `—`. The agent already handles permission failures gracefully in device info collection.
- **[Update scan accuracy]** → `softwareupdate -l` results can be stale or vary by macOS version. A daily scan is a reasonable approximation, not a real-time guarantee. Acceptable for compliance reporting.
- **[First-heartbeat gap]** → Until the daily scan completes (~10-30s on startup), pending_updates shows as "not yet scanned". This is fine — the instant checks (firewall, encryption) are available immediately.
