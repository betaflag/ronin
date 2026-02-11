package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/betaflag/ronin/internal/protocol"
	"github.com/betaflag/ronin/internal/store"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Server struct {
	Addr             string
	Token            string
	Version          string
	UpdateBinaryPath string
	Registry         *Registry
	Store            *store.Store
	Tunnels          *TunnelManager
	Updates          chan []AgentInfo
	Log              *EventLog
	Events           chan []Event
	httpSrv          *http.Server
}

func New(addr string) *Server {
	home, _ := os.UserHomeDir()
	dbPath := filepath.Join(home, ".ronin", "ronin.db")
	st, err := store.Open(dbPath)
	if err != nil {
		log.Printf("WARNING: failed to open store: %v (running without persistence)", err)
	}

	return &Server{
		Addr:     addr,
		Registry: NewRegistry(st),
		Store:    st,
		Tunnels:  NewTunnelManager(),
		Updates:  make(chan []AgentInfo, 16),
		Log:      &EventLog{},
		Events:   make(chan []Event, 16),
	}
}

func (s *Server) Start(ctx context.Context) error {
	s.loadFromStore()

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWS)
	mux.HandleFunc("/ws/tunnel", s.handleTunnelWS)

	s.httpSrv = &http.Server{Addr: s.Addr, Handler: mux}

	go s.offlineDetector(ctx)

	if s.Token == "" {
		log.Println("WARNING: No --token set. Server is accepting unauthenticated connections.")
	}
	log.Printf("server listening on %s", s.Addr)
	err := s.httpSrv.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func (s *Server) Dismiss(id string) {
	s.Registry.Delete(id)
	if s.Store != nil {
		s.Store.DeleteAgent(id)
	}
}

func (s *Server) Shutdown() {
	s.Registry.CloseAll()
	if s.httpSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		s.httpSrv.Shutdown(ctx)
	}
	if s.Store != nil {
		s.Store.Close()
	}
}

func (s *Server) loadFromStore() {
	if s.Store == nil {
		return
	}

	if err := s.Store.Prune(7 * 24 * time.Hour); err != nil {
		log.Printf("store prune error: %v", err)
	}

	agents, err := s.Store.LoadAgents()
	if err != nil {
		log.Printf("store load agents error: %v", err)
		return
	}

	for _, snap := range agents {
		s.Registry.LoadFromSnapshot(snap.AgentID, snap.Payload, snap.LastSeen)
		metrics, err := s.Store.LoadMetrics(snap.AgentID, ringCap)
		if err != nil {
			log.Printf("store load metrics for %s: %v", snap.AgentID, err)
			continue
		}
		s.Registry.FillHistory(snap.AgentID, metrics)
	}

	if len(agents) > 0 {
		log.Printf("loaded %d agents from store", len(agents))
	}
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if s.Token != "" {
		auth := r.Header.Get("Authorization")
		token := strings.TrimPrefix(auth, "Bearer ")
		if auth == "" || auth == token || subtle.ConstantTimeCompare([]byte(token), []byte(s.Token)) != 1 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade error: %v", err)
		return
	}
	defer conn.Close()

	var agentID string

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			if agentID != "" {
				s.Tunnels.CloseByAgent(agentID)
				s.Registry.Remove(agentID)
				s.emitEvent(Event{Timestamp: time.Now(), Type: "disconnect", AgentID: agentID})
				s.notifyTUI()
			}
			return
		}

		var env protocol.Envelope
		if err := json.Unmarshal(msg, &env); err != nil {
			log.Printf("invalid message: %v", err)
			continue
		}

		if env.Type == "" || env.AgentID == "" {
			continue
		}

		if agentID == "" {
			agentID = env.AgentID
			s.Registry.Register(agentID, conn)
			s.emitEvent(Event{Timestamp: time.Now(), Type: "connect", AgentID: agentID})
			s.notifyTUI()
		}

		switch env.Type {
		case protocol.TypeHeartbeat:
			s.handleHeartbeat(agentID, &env)
		case protocol.TypeUpdateRequest:
			s.handleUpdateRequest(agentID, &env)
		case protocol.TypeShellReady:
			log.Printf("shell ready from %s", agentID)
		}
	}
}

func (s *Server) handleHeartbeat(agentID string, env *protocol.Envelope) {
	hb, err := protocol.ParsePayload[protocol.HeartbeatPayload](env)
	if err != nil {
		log.Printf("bad heartbeat from %s: %v", agentID, err)
		return
	}

	s.Registry.Update(agentID, *hb)
	if s.Store != nil {
		if err := s.Store.SaveHeartbeat(agentID, *hb); err != nil {
			log.Printf("store save heartbeat for %s: %v", agentID, err)
		}
	}
	s.emitEvent(Event{
		Timestamp: time.Now(),
		Type:      "heartbeat",
		AgentID:   agentID,
		Detail:    fmt.Sprintf("cpu:%.0f%% mem:%.0f%% disk:%.0f%%", hb.CPUPct, hb.MemPct, hb.DiskPct),
	})
	s.notifyTUI()
}

func (s *Server) handleUpdateRequest(agentID string, env *protocol.Envelope) {
	req, err := protocol.ParsePayload[protocol.UpdateRequestPayload](env)
	if err != nil {
		log.Printf("bad update.request from %s: %v", agentID, err)
		return
	}

	if s.UpdateBinaryPath == "" {
		// No binary configured, respond with update.none
		s.sendUpdateNone(agentID)
		return
	}

	// Simple version comparison: if different, send update
	if req.Version == s.getVersion() {
		s.sendUpdateNone(agentID)
		return
	}

	s.emitEvent(Event{Timestamp: time.Now(), Type: "update", AgentID: agentID, Detail: fmt.Sprintf("v%s → v%s", req.Version, s.getVersion())})
	if err := s.PushUpdate(agentID, s.UpdateBinaryPath); err != nil {
		log.Printf("failed to push update to %s: %v", agentID, err)
	}
}

func (s *Server) sendUpdateNone(agentID string) {
	env, err := protocol.NewEnvelope(protocol.TypeUpdateNone, "", nil)
	if err != nil {
		return
	}
	data, _ := json.Marshal(env)
	s.Registry.Send(agentID, websocket.TextMessage, data)
}

func (s *Server) getVersion() string {
	return s.Version
}

func (s *Server) PushUpdate(agentID string, binaryPath string) error {
	// Send update.start envelope
	env, err := protocol.NewEnvelope(protocol.TypeUpdateStart, "", nil)
	if err != nil {
		return fmt.Errorf("create envelope: %w", err)
	}
	envData, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("marshal envelope: %w", err)
	}
	if err := s.Registry.Send(agentID, websocket.TextMessage, envData); err != nil {
		return fmt.Errorf("send update.start: %w", err)
	}

	// Send binary frame
	binary, err := os.ReadFile(binaryPath)
	if err != nil {
		return fmt.Errorf("read binary: %w", err)
	}
	if err := s.Registry.Send(agentID, websocket.BinaryMessage, binary); err != nil {
		return fmt.Errorf("send binary: %w", err)
	}

	s.emitEvent(Event{Timestamp: time.Now(), Type: "update", AgentID: agentID, Detail: fmt.Sprintf("pushed %d bytes", len(binary))})
	return nil
}

func (s *Server) notifyTUI() {
	snapshot := s.Registry.List()
	select {
	case s.Updates <- snapshot:
	default:
	}
}

func (s *Server) emitEvent(e Event) {
	s.Log.Add(e)
	snapshot := s.Log.Recent(20)
	select {
	case s.Events <- snapshot:
	default:
	}
}

func (s *Server) offlineDetector(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			purged := s.Registry.MarkOfflineIfStale(90 * time.Second)
			if s.Store != nil {
				for _, id := range purged {
					s.Store.DeleteAgent(id)
				}
			}
			s.notifyTUI()
		}
	}
}

func (s *Server) handleTunnelWS(w http.ResponseWriter, r *http.Request) {
	if s.Token != "" {
		auth := r.Header.Get("Authorization")
		token := strings.TrimPrefix(auth, "Bearer ")
		if auth == "" || auth == token || subtle.ConstantTimeCompare([]byte(token), []byte(s.Token)) != 1 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	tunnelID := r.URL.Query().Get("id")
	if tunnelID == "" {
		http.Error(w, "missing tunnel id", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("tunnel upgrade error: %v", err)
		return
	}
	defer conn.Close()

	if !s.Tunnels.RegisterAgentWS(tunnelID, conn) {
		log.Printf("tunnel %s not found", tunnelID)
		return
	}

	// Block until tunnel is done
	s.Tunnels.WaitDone(tunnelID)
}

func (s *Server) OpenShell(agentID string) (int, error) {
	// Check if agent is online
	agent, ok := s.Registry.Get(agentID)
	if !ok || agent.Status != "online" {
		return 0, fmt.Errorf("agent %s not available", agentID)
	}

	// Check for existing tunnel
	if existing := s.Tunnels.GetByAgent(agentID); existing != nil {
		return existing.Port, nil
	}

	// Create new tunnel
	tunnel, err := s.Tunnels.Open(agentID)
	if err != nil {
		return 0, fmt.Errorf("open tunnel: %w", err)
	}

	// Send shell.open to agent
	env, err := protocol.NewEnvelope(protocol.TypeShellOpen, "", protocol.ShellOpenPayload{
		TunnelID: tunnel.ID,
	})
	if err != nil {
		s.Tunnels.Close(tunnel.ID)
		return 0, fmt.Errorf("create envelope: %w", err)
	}
	data, err := json.Marshal(env)
	if err != nil {
		s.Tunnels.Close(tunnel.ID)
		return 0, fmt.Errorf("marshal envelope: %w", err)
	}
	if err := s.Registry.Send(agentID, websocket.TextMessage, data); err != nil {
		s.Tunnels.Close(tunnel.ID)
		return 0, fmt.Errorf("send shell.open: %w", err)
	}

	s.emitEvent(Event{Timestamp: time.Now(), Type: "shell", AgentID: agentID, Detail: fmt.Sprintf("tunnel on port %d", tunnel.Port)})
	return tunnel.Port, nil
}
