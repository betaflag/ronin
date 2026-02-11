package server

import (
	"sync"
	"time"
)

const eventLogCap = 100

type Event struct {
	Timestamp time.Time
	Type      string // "heartbeat", "connect", "disconnect", "alert"
	AgentID   string
	Detail    string
}

type EventLog struct {
	mu    sync.Mutex
	data  [eventLogCap]Event
	count int
}

func (l *EventLog) Add(e Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.data[l.count%eventLogCap] = e
	l.count++
}

func (l *EventLog) Recent(n int) []Event {
	l.mu.Lock()
	defer l.mu.Unlock()

	total := l.count
	if total > eventLogCap {
		total = eventLogCap
	}
	if n > total {
		n = total
	}
	if n <= 0 {
		return nil
	}

	result := make([]Event, n)
	// newest first
	for i := 0; i < n; i++ {
		result[i] = l.data[(l.count-1-i)%eventLogCap]
	}
	return result
}
