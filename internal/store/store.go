package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/betaflag/ronin/internal/protocol"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type AgentSnapshot struct {
	AgentID  string
	Payload  protocol.HeartbeatPayload
	LastSeen time.Time
}

type MetricRow struct {
	AgentID string
	TS      time.Time
	CPU     float64
	Mem     float64
	Disk    float64
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS agent_snapshots (
			agent_id  TEXT PRIMARY KEY,
			payload   TEXT,
			last_seen DATETIME
		)
	`); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS metrics (
			agent_id TEXT,
			ts       DATETIME,
			cpu      REAL,
			mem      REAL,
			disk     REAL
		)
	`); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_metrics_agent_ts ON metrics(agent_id, ts)
	`); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS aliases (
			agent_id TEXT PRIMARY KEY,
			name     TEXT NOT NULL
		)
	`); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) SaveHeartbeat(agentID string, hb protocol.HeartbeatPayload) error {
	payloadJSON, err := json.Marshal(hb)
	if err != nil {
		return err
	}
	now := time.Now().UTC()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`
		INSERT INTO agent_snapshots (agent_id, payload, last_seen)
		VALUES (?, ?, ?)
		ON CONFLICT(agent_id) DO UPDATE SET payload=excluded.payload, last_seen=excluded.last_seen
	`, agentID, string(payloadJSON), now); err != nil {
		return err
	}

	if _, err := tx.Exec(`
		INSERT INTO metrics (agent_id, ts, cpu, mem, disk)
		VALUES (?, ?, ?, ?, ?)
	`, agentID, now, hb.CPUPct, hb.MemPct, hb.DiskPct); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) LoadAgents() ([]AgentSnapshot, error) {
	rows, err := s.db.Query("SELECT agent_id, payload, last_seen FROM agent_snapshots")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []AgentSnapshot
	for rows.Next() {
		var snap AgentSnapshot
		var payloadJSON string
		if err := rows.Scan(&snap.AgentID, &payloadJSON, &snap.LastSeen); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(payloadJSON), &snap.Payload); err != nil {
			continue // skip corrupted rows
		}
		agents = append(agents, snap)
	}
	return agents, rows.Err()
}

func (s *Store) LoadMetrics(agentID string, limit int) ([]MetricRow, error) {
	rows, err := s.db.Query(`
		SELECT agent_id, ts, cpu, mem, disk
		FROM metrics
		WHERE agent_id = ?
		ORDER BY ts DESC
		LIMIT ?
	`, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []MetricRow
	for rows.Next() {
		var m MetricRow
		if err := rows.Scan(&m.AgentID, &m.TS, &m.CPU, &m.Mem, &m.Disk); err != nil {
			return nil, err
		}
		metrics = append(metrics, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Reverse to oldest-first order
	for i, j := 0, len(metrics)-1; i < j; i, j = i+1, j-1 {
		metrics[i], metrics[j] = metrics[j], metrics[i]
	}
	return metrics, nil
}

func (s *Store) DeleteAgent(agentID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM agent_snapshots WHERE agent_id = ?", agentID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM metrics WHERE agent_id = ?", agentID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Prune(olderThan time.Duration) error {
	cutoff := time.Now().UTC().Add(-olderThan)
	_, err := s.db.Exec("DELETE FROM metrics WHERE ts < ?", cutoff)
	return err
}

func (s *Store) GetAlias(agentID string) string {
	var name string
	err := s.db.QueryRow("SELECT name FROM aliases WHERE agent_id = ?", agentID).Scan(&name)
	if err != nil {
		return ""
	}
	return name
}

func (s *Store) SetAlias(agentID, name string) error {
	_, err := s.db.Exec(`
		INSERT INTO aliases (agent_id, name) VALUES (?, ?)
		ON CONFLICT(agent_id) DO UPDATE SET name=excluded.name
	`, agentID, name)
	return err
}

func (s *Store) DeleteAlias(agentID string) error {
	_, err := s.db.Exec("DELETE FROM aliases WHERE agent_id = ?", agentID)
	return err
}
