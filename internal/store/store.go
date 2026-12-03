package store

import (
	"database/sql"
	"encoding/json"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"time"
)

type Store struct{ db *sql.DB }
type Run struct {
	ID        string `json:"id"`
	Digest    string `json:"digest"`
	Model     string `json:"model"`
	Status    string `json:"status"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt,omitempty"`
}
type Event struct {
	Seq     int             `json:"seq"`
	Type    string          `json:"type"`
	Time    string          `json:"time"`
	Payload json.RawMessage `json:"payload"`
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "state.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;
CREATE TABLE IF NOT EXISTS runs (id TEXT PRIMARY KEY,digest TEXT NOT NULL,model TEXT NOT NULL,status TEXT NOT NULL,started_at TEXT NOT NULL,ended_at TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS events (run_id TEXT NOT NULL,seq INTEGER NOT NULL,type TEXT NOT NULL,time TEXT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(run_id,seq));
PRAGMA user_version=1;`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Create(r Run) error {
	_, err := s.db.Exec("INSERT INTO runs(id,digest,model,status,started_at) VALUES(?,?,?,?,?)", r.ID, r.Digest, r.Model, "CREATED", time.Now().UTC().Format(time.RFC3339Nano))
	return err
}
func (s *Store) Transition(id, status string, terminal bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	end := ""
	if terminal {
		end = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if _, err = tx.Exec("UPDATE runs SET status=?,ended_at=? WHERE id=?", status, end, id); err != nil {
		return err
	}
	b, _ := json.Marshal(map[string]string{"status": status})
	_, err = tx.Exec("INSERT INTO events SELECT ?,COALESCE(MAX(seq),0)+1,'state',?,? FROM events WHERE run_id=?", id, time.Now().UTC().Format(time.RFC3339Nano), string(b), id)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) Event(id, kind string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT INTO events SELECT ?,COALESCE(MAX(seq),0)+1,?,?,? FROM events WHERE run_id=?", id, kind, time.Now().UTC().Format(time.RFC3339Nano), string(b), id)
	return err
}
func (s *Store) Runs() ([]Run, error) {
	rows, err := s.db.Query("SELECT id,digest,model,status,started_at,ended_at FROM runs ORDER BY started_at DESC LIMIT 100")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.ID, &r.Digest, &r.Model, &r.Status, &r.StartedAt, &r.EndedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Store) Events(id string) ([]Event, error) {
	rows, err := s.db.Query("SELECT seq,type,time,payload FROM events WHERE run_id=? ORDER BY seq", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var p string
		if err := rows.Scan(&e.Seq, &e.Type, &e.Time, &p); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(p)
		out = append(out, e)
	}
	return out, rows.Err()
}
