package agent

import (
	"context"
	"log"
	"sync"
	"time"
)

type ComplianceScanCache struct {
	mu             sync.RWMutex
	firewallOn     bool
	diskEncrypted  bool
	pendingUpdates int
	scannedAt      time.Time
}

func NewComplianceScanCache(ctx context.Context) *ComplianceScanCache {
	c := &ComplianceScanCache{pendingUpdates: -1}
	go func() {
		c.quickScan()
		c.slowScan()
		quickTicker := time.NewTicker(5 * time.Minute)
		slowTicker := time.NewTicker(24 * time.Hour)
		defer quickTicker.Stop()
		defer slowTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-quickTicker.C:
				c.quickScan()
			case <-slowTicker.C:
				c.slowScan()
			}
		}
	}()
	return c
}

func (c *ComplianceScanCache) Get() ComplianceInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return ComplianceInfo{
		FirewallOn:     c.firewallOn,
		DiskEncrypted:  c.diskEncrypted,
		PendingUpdates: c.pendingUpdates,
		ScannedAt:      c.scannedAt,
	}
}

// quickScan checks firewall and encryption (fast, every 5 min)
func (c *ComplianceScanCache) quickScan() {
	fw := checkFirewall()
	enc := checkDiskEncryption()
	c.mu.Lock()
	c.firewallOn = fw
	c.diskEncrypted = enc
	c.mu.Unlock()
}

// slowScan checks pending updates (slow, every 24h)
func (c *ComplianceScanCache) slowScan() {
	count, err := checkPendingUpdates()
	if err != nil {
		log.Printf("compliance scan failed: %v", err)
		return
	}
	c.mu.Lock()
	c.pendingUpdates = count
	c.scannedAt = time.Now()
	c.mu.Unlock()
}
