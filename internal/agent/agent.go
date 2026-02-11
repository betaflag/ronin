package agent

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/betaflag/ronin/internal/protocol"
	"github.com/gorilla/websocket"
)

var Version = "dev"

type Agent struct {
	ID        string
	ServerURL string
	Token     string
	Interval  time.Duration
	version    string
	geo        *GeoCache
	device     DeviceInfo
	compliance *ComplianceScanCache
	writeMu    sync.Mutex
}

func New(serverURL string, interval time.Duration, token string) *Agent {
	return &Agent{
		ID:        LoadOrCreateID(),
		ServerURL: serverURL,
		Token:     token,
		Interval:  interval,
		version:   Version,
	}
}

func (a *Agent) Run(ctx context.Context) {
	a.device = CollectDeviceInfo()
	a.geo = NewGeoCache(ctx)
	a.compliance = NewComplianceScanCache(ctx)
	const reconnect = 5 * time.Second

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		conn, _, err := websocket.DefaultDialer.Dial(a.ServerURL, a.authHeader())
		if err != nil {
			log.Printf("connect failed: %v (retry in %v)", err, reconnect)
			select {
			case <-time.After(reconnect):
			case <-ctx.Done():
				return
			}
			continue
		}

		log.Printf("connected as %s", a.ID)

		a.runSession(ctx, conn)
		conn.Close()

		select {
		case <-ctx.Done():
			return
		default:
		}
	}
}

type incomingMsg struct {
	msgType int
	data    []byte
}

func (a *Agent) runSession(ctx context.Context, conn *websocket.Conn) {
	// Send immediate heartbeat
	a.sendHeartbeat(conn)

	ticker := time.NewTicker(a.Interval)
	defer ticker.Stop()

	incoming := make(chan incomingMsg)
	go func() {
		defer close(incoming)
		for {
			msgType, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			incoming <- incomingMsg{msgType, data}
		}
	}()

	expectBinary := false
	for {
		select {
		case <-ctx.Done():
			a.writeMsg(conn, websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			return
		case <-ticker.C:
			if err := a.sendHeartbeat(conn); err != nil {
				log.Printf("heartbeat send failed: %v", err)
				return
			}
		case msg, ok := <-incoming:
			if !ok {
				// Read loop ended (connection closed)
				return
			}
			if expectBinary && msg.msgType == websocket.BinaryMessage {
				expectBinary = false
				if err := ApplyUpdate(msg.data); err != nil {
					log.Printf("update failed: %v", err)
				}
				continue
			}
			if msg.msgType == websocket.TextMessage {
				var env protocol.Envelope
				if err := json.Unmarshal(msg.data, &env); err != nil {
					log.Printf("invalid message from server: %v", err)
					continue
				}
				switch env.Type {
				case protocol.TypeUpdateStart:
					log.Println("update incoming...")
					expectBinary = true
				case protocol.TypeUpdateNone:
					log.Println("already up to date")
				case protocol.TypeShellOpen:
					payload, err := protocol.ParsePayload[protocol.ShellOpenPayload](&env)
					if err != nil {
						log.Printf("bad shell.open: %v", err)
						continue
					}
					go a.openTunnel(ctx, conn, payload.TunnelID)
				}
			}
		}
	}
}

func (a *Agent) writeMsg(conn *websocket.Conn, msgType int, data []byte) error {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	return conn.WriteMessage(msgType, data)
}

func (a *Agent) authHeader() http.Header {
	if a.Token == "" {
		return nil
	}
	return http.Header{"Authorization": {"Bearer " + a.Token}}
}

func (a *Agent) sendHeartbeat(conn *websocket.Conn) error {
	info := CollectSysInfo(a.device)
	geo := a.geo.Get()
	info.PublicIP = geo.PublicIP
	info.City = geo.City
	info.Country = geo.Country
	info.Version = a.version
	ci := a.compliance.Get()
	info.FirewallOn = ci.FirewallOn
	info.DiskEncrypted = ci.DiskEncrypted
	info.PendingUpdates = ci.PendingUpdates
	if !ci.ScannedAt.IsZero() {
		info.ComplianceTS = ci.ScannedAt.UTC().Format(time.RFC3339)
	}
	env, err := protocol.NewEnvelope(protocol.TypeHeartbeat, a.ID, info)
	if err != nil {
		return err
	}
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return a.writeMsg(conn, websocket.TextMessage, data)
}
