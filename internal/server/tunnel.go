package server

import (
	"log"
	"net"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Tunnel struct {
	ID       string
	AgentID  string
	Port     int
	listener net.Listener
	agentWS  *websocket.Conn
	ready    chan struct{} // closed when agent tunnel WS connects
	done     chan struct{} // closed when tunnel tears down
}

type TunnelManager struct {
	mu      sync.Mutex
	tunnels map[string]*Tunnel // tunnel_id → Tunnel
	byAgent map[string]string  // agent_id → tunnel_id
}

func NewTunnelManager() *TunnelManager {
	return &TunnelManager{
		tunnels: make(map[string]*Tunnel),
		byAgent: make(map[string]string),
	}
}

func (tm *TunnelManager) Open(agentID string) (*Tunnel, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tid, ok := tm.byAgent[agentID]; ok {
		if t, ok := tm.tunnels[tid]; ok {
			log.Printf("tunnel: reusing existing tunnel %s for agent %s on port %d", tid, agentID, t.Port)
			return t, nil
		}
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	port := ln.Addr().(*net.TCPAddr).Port
	tid := uuid.New().String()

	t := &Tunnel{
		ID:       tid,
		AgentID:  agentID,
		Port:     port,
		listener: ln,
		ready:    make(chan struct{}),
		done:     make(chan struct{}),
	}

	tm.tunnels[tid] = t
	tm.byAgent[agentID] = tid

	go tm.acceptLoop(t)

	log.Printf("tunnel: created %s for agent %s on port %d", tid, agentID, port)
	return t, nil
}

func (tm *TunnelManager) RegisterAgentWS(tunnelID string, conn *websocket.Conn) bool {
	tm.mu.Lock()
	t, ok := tm.tunnels[tunnelID]
	if !ok {
		tm.mu.Unlock()
		log.Printf("tunnel: RegisterAgentWS failed - tunnel %s not found", tunnelID)
		return false
	}
	t.agentWS = conn
	tm.mu.Unlock()

	close(t.ready)
	log.Printf("tunnel: agent WS registered for tunnel %s", tunnelID)
	return true
}

func (tm *TunnelManager) Close(tunnelID string) {
	tm.mu.Lock()
	t, ok := tm.tunnels[tunnelID]
	if !ok {
		tm.mu.Unlock()
		return
	}
	delete(tm.tunnels, tunnelID)
	delete(tm.byAgent, t.AgentID)
	tm.mu.Unlock()

	log.Printf("tunnel: closing %s (agent %s, port %d)", tunnelID, t.AgentID, t.Port)

	t.listener.Close()
	if t.agentWS != nil {
		t.agentWS.Close()
	}

	select {
	case <-t.done:
	default:
		close(t.done)
	}
}

func (tm *TunnelManager) CloseByAgent(agentID string) {
	tm.mu.Lock()
	tid, ok := tm.byAgent[agentID]
	tm.mu.Unlock()
	if ok {
		log.Printf("tunnel: CloseByAgent called for agent %s (tunnel %s)", agentID, tid)
		tm.Close(tid)
	}
}

func (tm *TunnelManager) GetByAgent(agentID string) *Tunnel {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tid, ok := tm.byAgent[agentID]
	if !ok {
		return nil
	}
	return tm.tunnels[tid]
}

func (tm *TunnelManager) WaitDone(tunnelID string) {
	tm.mu.Lock()
	t, ok := tm.tunnels[tunnelID]
	tm.mu.Unlock()
	if !ok {
		log.Printf("tunnel: WaitDone - tunnel %s not found, returning immediately", tunnelID)
		return
	}
	<-t.done
	log.Printf("tunnel: WaitDone - tunnel %s done", tunnelID)
}

func (tm *TunnelManager) acceptLoop(t *Tunnel) {
	defer tm.Close(t.ID)

	log.Printf("tunnel: acceptLoop waiting for SSH client on port %d (tunnel %s)", t.Port, t.ID)

	conn, err := t.listener.Accept()
	if err != nil {
		log.Printf("tunnel: acceptLoop accept error for %s: %v", t.ID, err)
		return
	}
	defer conn.Close()

	log.Printf("tunnel: SSH client connected to port %d (tunnel %s)", t.Port, t.ID)

	select {
	case <-t.ready:
		log.Printf("tunnel: agent WS ready, starting bridge (tunnel %s)", t.ID)
	case <-t.done:
		log.Printf("tunnel: tunnel done before agent WS ready (tunnel %s)", t.ID)
		return
	}

	done := make(chan struct{}, 2)

	// TCP → WS
	go func() {
		defer func() { done <- struct{}{} }()
		buf := make([]byte, 32*1024)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				if werr := t.agentWS.WriteMessage(websocket.BinaryMessage, buf[:n]); werr != nil {
					log.Printf("tunnel: TCP→WS write error: %v (tunnel %s)", werr, t.ID)
					return
				}
			}
			if err != nil {
				log.Printf("tunnel: TCP→WS read error: %v (tunnel %s)", err, t.ID)
				return
			}
		}
	}()

	// WS → TCP
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			_, data, err := t.agentWS.ReadMessage()
			if err != nil {
				log.Printf("tunnel: WS→TCP read error: %v (tunnel %s)", err, t.ID)
				return
			}
			if _, err := conn.Write(data); err != nil {
				log.Printf("tunnel: WS→TCP write error: %v (tunnel %s)", err, t.ID)
				return
			}
		}
	}()

	<-done
	log.Printf("tunnel: bridge closed (tunnel %s)", t.ID)
}
