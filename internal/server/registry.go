package server

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/betaflag/ronin/internal/protocol"
	"github.com/betaflag/ronin/internal/store"
	"github.com/gorilla/websocket"
)

const ringCap = 60

type RingBuffer struct {
	data  [ringCap]float64
	count int
}

func (r *RingBuffer) Add(v float64) {
	r.data[r.count%ringCap] = v
	r.count++
}

func (r *RingBuffer) Values() []float64 {
	if r.count == 0 {
		return nil
	}
	n := r.count
	if n > ringCap {
		n = ringCap
	}
	vals := make([]float64, n)
	start := 0
	if r.count > ringCap {
		start = r.count % ringCap
	}
	for i := 0; i < n; i++ {
		vals[i] = r.data[(start+i)%ringCap]
	}
	return vals
}

type wsConn struct {
	mu   sync.Mutex
	conn *websocket.Conn
}

type AgentInfo struct {
	protocol.HeartbeatPayload
	ID       string
	Alias    string
	Status   string // "online" | "offline"
	LastSeen time.Time
	ws       *wsConn
	CPUHist  RingBuffer
	MemHist  RingBuffer
	DiskHist RingBuffer
}

type Registry struct {
	mu    sync.RWMutex
	agents map[string]*AgentInfo
	store  *store.Store
}

func NewRegistry(st *store.Store) *Registry {
	return &Registry{
		agents: make(map[string]*AgentInfo),
		store:  st,
	}
}

func (r *Registry) getAlias(id string) string {
	if r.store == nil {
		return ""
	}
	return r.store.GetAlias(id)
}

func (r *Registry) LoadFromSnapshot(id string, hb protocol.HeartbeatPayload, lastSeen time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.agents[id] = &AgentInfo{
		HeartbeatPayload: hb,
		ID:               id,
		Alias:            r.getAlias(id),
		Status:           "offline",
		LastSeen:         lastSeen,
	}
}

func (r *Registry) FillHistory(id string, metrics []store.MetricRow) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.agents[id]
	if !ok {
		return
	}
	for _, m := range metrics {
		a.CPUHist.Add(m.CPU)
		a.MemHist.Add(m.Mem)
		a.DiskHist.Add(m.Disk)
	}
}

func (r *Registry) Register(id string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.agents[id]; ok {
		a.ws = &wsConn{conn: conn}
		a.Status = "online"
		a.LastSeen = time.Now()
		a.Alias = r.getAlias(id)
		return
	}
	r.agents[id] = &AgentInfo{
		ID:       id,
		Alias:    r.getAlias(id),
		Status:   "online",
		LastSeen: time.Now(),
		ws:       &wsConn{conn: conn},
	}
}

func (r *Registry) Update(id string, hb protocol.HeartbeatPayload) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.agents[id]
	if !ok {
		return
	}
	a.HeartbeatPayload = hb
	a.Status = "online"
	a.LastSeen = time.Now()
	a.CPUHist.Add(hb.CPUPct)
	a.MemHist.Add(hb.MemPct)
	a.DiskHist.Add(hb.DiskPct)
	a.Alias = r.getAlias(id)
}

func (r *Registry) Remove(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.agents[id]; ok {
		a.Status = "offline"
		a.ws = nil
	}
}

func (r *Registry) Delete(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.agents[id]; ok && a.Status == "offline" {
		delete(r.agents, id)
	}
}

func (r *Registry) Rename(id, name string) {
	if r.store != nil {
		if name == "" {
			if err := r.store.DeleteAlias(id); err != nil {
				log.Printf("store delete alias for %s: %v", id, err)
			}
		} else {
			if err := r.store.SetAlias(id, name); err != nil {
				log.Printf("store set alias for %s: %v", id, err)
			}
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.agents[id]; ok {
		a.Alias = name
	}
}

func (r *Registry) Send(id string, msgType int, data []byte) error {
	r.mu.RLock()
	a, ok := r.agents[id]
	if !ok || a.Status != "online" || a.ws == nil {
		r.mu.RUnlock()
		return fmt.Errorf("agent %s not available", id)
	}
	ws := a.ws
	r.mu.RUnlock()
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return ws.conn.WriteMessage(msgType, data)
}

func (r *Registry) Get(id string) (AgentInfo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.agents[id]
	if !ok {
		return AgentInfo{}, false
	}
	return *a, true
}

func (r *Registry) List() []AgentInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]AgentInfo, 0, len(r.agents))
	for _, a := range r.agents {
		list = append(list, *a)
	}
	return list
}

const purgeTimeout = time.Hour

func (r *Registry) CloseAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.agents {
		if a.ws != nil {
			a.ws.conn.WriteMessage(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, "server shutdown"))
			a.ws.conn.Close()
			a.ws = nil
			a.Status = "offline"
		}
	}
}

func (r *Registry) MarkOfflineIfStale(timeout time.Duration) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	var purged []string
	for id, a := range r.agents {
		if a.Status == "online" && now.Sub(a.LastSeen) > timeout {
			a.Status = "offline"
			a.ws = nil
		} else if a.Status == "offline" && now.Sub(a.LastSeen) > purgeTimeout {
			delete(r.agents, id)
			purged = append(purged, id)
		}
	}
	return purged
}
