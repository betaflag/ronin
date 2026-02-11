package protocol

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	TypeHeartbeat      = "heartbeat"
	TypeUpdateStart    = "update.start"
	TypeUpdateRequest  = "update.request"
	TypeUpdateNone     = "update.none"
	TypeShellOpen      = "shell.open"
	TypeShellReady     = "shell.ready"
	TypeShellClose     = "shell.close"
)

type Envelope struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	AgentID   string          `json:"agent_id"`
	Timestamp string          `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}

type HeartbeatPayload struct {
	Hostname     string  `json:"hostname"`
	OS           string  `json:"os"`
	Arch         string  `json:"arch"`
	IP           string  `json:"ip"`
	PublicIP     string  `json:"public_ip"`
	City         string  `json:"city"`
	Country      string  `json:"country"`
	OSVersion    string  `json:"os_version"`
	PlatformName string  `json:"platform_name"`
	ModelID      string  `json:"model_id"`
	ModelName    string  `json:"model_name"`
	Manufacturer string  `json:"manufacturer"`
	CPUPct         float64 `json:"cpu_pct"`
	MemPct         float64 `json:"mem_pct"`
	DiskPct        float64 `json:"disk_pct"`
	UptimeSecs     int64   `json:"uptime_secs"`
	Version        string  `json:"version,omitempty"`
	FirewallOn     bool    `json:"firewall_on,omitempty"`
	DiskEncrypted  bool    `json:"disk_encrypted,omitempty"`
	PendingUpdates int     `json:"pending_updates,omitempty"`
	ComplianceTS   string  `json:"compliance_ts,omitempty"`
	SerialNumber   string  `json:"serial_number,omitempty"`
	LastLogin      string  `json:"last_login,omitempty"`
	IdleSecs       int64   `json:"idle_secs,omitempty"`
}

type UpdateRequestPayload struct {
	Version string `json:"version"`
}

type ShellOpenPayload struct {
	TunnelID string `json:"tunnel_id"`
}

type ShellReadyPayload struct {
	TunnelID string `json:"tunnel_id"`
}

type ShellClosePayload struct {
	TunnelID string `json:"tunnel_id"`
}

func NewEnvelope(msgType, agentID string, payload interface{}) (*Envelope, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Envelope{
		Type:      msgType,
		ID:        uuid.New().String(),
		AgentID:   agentID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   raw,
	}, nil
}

func ParsePayload[T any](env *Envelope) (*T, error) {
	var v T
	if err := json.Unmarshal(env.Payload, &v); err != nil {
		return nil, err
	}
	return &v, nil
}
