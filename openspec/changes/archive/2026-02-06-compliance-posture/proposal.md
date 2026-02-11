## Why

For SOC2 and ISO27001 compliance, the fleet administrator needs visibility into the security posture of each device — specifically whether OS updates are current, disk encryption is enabled, and the firewall is active. Currently, Ronin collects performance metrics but no compliance-related data.

## What Changes

- Agent collects compliance data: firewall status, disk encryption status, and pending OS updates count
- Firewall and encryption checks run every heartbeat (instant system calls)
- Pending updates check runs on a daily scan cadence (slow network call), cached like GeoCache
- Heartbeat payload extended with compliance fields
- Server registry stores compliance fields per agent
- Detail view gains a "Compliance" panel showing all three checks with status indicators
- Fleet table gains a `CMP` column with a combined compliance indicator (● all pass, ▲ something off, — not yet scanned/offline)

## Capabilities

### New Capabilities
- `compliance-checks`: Agent-side compliance data collection (firewall, encryption, pending updates) with platform-specific implementations for macOS and Windows
- `compliance-panel`: TUI compliance panel in the detail view and compliance column in the fleet table

### Modified Capabilities
- `protocol`: Heartbeat payload extended with compliance fields (firewall_on, disk_encrypted, pending_updates, compliance_ts)
- `server`: AgentInfo registry extended with compliance fields
- `agent-core`: Heartbeat loop merges compliance data into payload
- `tui-dashboard`: Fleet table gains CMP column with combined compliance indicator
- `agent-detail-view`: Detail view gains a Compliance panel below Resources

## Impact

- `internal/protocol/message.go` — new fields on HeartbeatPayload
- `internal/agent/compliance.go` — new file, instant checks (firewall, encryption)
- `internal/agent/compliance_darwin.go` — macOS platform checks
- `internal/agent/compliance_windows.go` — Windows platform checks
- `internal/agent/compliance_scan.go` — new file, daily scan cache for pending updates
- `internal/agent/agent.go` — merge compliance into heartbeat
- `internal/server/registry.go` — new fields on AgentInfo
- `internal/tui/detail.go` — compliance panel rendering
- `internal/tui/dashboard.go` — CMP column in fleet table
