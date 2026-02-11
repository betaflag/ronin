package agent

import "time"

type ComplianceInfo struct {
	FirewallOn     bool
	DiskEncrypted  bool
	PendingUpdates int
	ScannedAt      time.Time
}
