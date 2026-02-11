## 1. Protocol & server fields

- [x] 1.1 Add `FirewallOn bool`, `DiskEncrypted bool`, `PendingUpdates int`, `ComplianceTS string` fields to `HeartbeatPayload` in `internal/protocol/message.go`
- [x] 1.2 Add `FirewallOn bool`, `DiskEncrypted bool`, `PendingUpdates int`, `ComplianceTS string` fields to `AgentInfo` in `internal/server/registry.go`
- [x] 1.3 Update `Registry.Update()` to copy compliance fields from heartbeat payload to AgentInfo

## 2. Instant compliance checks (agent)

- [x] 2.1 Create `internal/agent/compliance.go` with `ComplianceInfo` struct and `collectCompliance()` function signature
- [x] 2.2 Create `internal/agent/compliance_darwin.go` with `checkFirewall() bool` (reads `com.apple.alf globalstate`) and `checkDiskEncryption() bool` (runs `fdesetup status`)
- [x] 2.3 Create `internal/agent/compliance_windows.go` with `checkFirewall() bool` (runs `netsh advfirewall`) and `checkDiskEncryption() bool` (runs `manage-bde -status`)
- [x] 2.4 Create `internal/agent/compliance_other.go` (build tag fallback) returning false for both checks
- [x] 2.5 Implement `collectCompliance()` in `compliance.go` that calls platform-specific `checkFirewall()` and `checkDiskEncryption()`, returns `ComplianceInfo`

## 3. Daily scan cache (agent)

- [x] 3.1 Create `internal/agent/compliance_scan.go` with `ComplianceScanCache` struct (same pattern as `GeoCache`): `sync.RWMutex`, `pendingUpdates int` (init -1), `scannedAt time.Time`
- [x] 3.2 Implement `NewComplianceScanCache(ctx)` — runs initial scan in background goroutine, starts 24h refresh loop
- [x] 3.3 Implement `Get()` returning `(pendingUpdates int, scannedAt time.Time)`
- [x] 3.4 Add `checkPendingUpdates() (int, error)` to `compliance_darwin.go` — runs `softwareupdate -l`, counts available updates
- [x] 3.5 Add `checkPendingUpdates() (int, error)` to `compliance_windows.go` — queries Windows Update COM API via PowerShell
- [x] 3.6 Add `checkPendingUpdates() (int, error)` to `compliance_other.go` — returns -1, nil

## 4. Agent heartbeat integration

- [x] 4.1 Add `compliance *ComplianceScanCache` field to `Agent` struct, initialize in `Run()` alongside GeoCache
- [x] 4.2 Update `sendHeartbeat()` to call `collectCompliance()` for instant checks and `a.compliance.Get()` for cached scan, merge into `HeartbeatPayload`

## 5. Fleet table CMP column

- [x] 5.1 Add `complianceIndicator(a AgentInfo) string` helper in `internal/tui/dashboard.go` — returns green `●`, yellow `▲`, or dim `—`
- [x] 5.2 Update `formatRow()` to append CMP column using `complianceIndicator()`
- [x] 5.3 Update `formatRowCompact()` to append CMP column
- [x] 5.4 Update fleet table header to include `CMP` column

## 6. Detail view compliance panel

- [x] 6.1 Add `renderComplianceContent(agent AgentInfo) string` in `internal/tui/detail.go` — renders Updates, Encryption, Firewall lines with status indicators
- [x] 6.2 Add `formatScanAge(t time.Time) string` helper — returns relative time like "3h", "1d", "—"
- [x] 6.3 Update `renderDetail()` to include compliance panel between resources and footer, adjust height distribution
- [x] 6.4 Update `renderDetailFlat()` to include compliance section

## 7. Build & verify

- [x] 7.1 Build and verify: agent sends compliance fields in heartbeat payload
- [x] 7.2 Verify: CMP column appears in fleet table with correct indicators
- [x] 7.3 Verify: compliance panel appears in detail view with correct status
- [x] 7.4 Verify: pending updates shows "… scanning" initially, then updates after scan completes
