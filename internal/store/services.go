package store

import (
	"encoding/json"
	"time"
)

// Service records contain configuration and operational metadata, never task text.
func (s *Store) InitServices() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS services (id TEXT PRIMARY KEY, name TEXT UNIQUE NOT NULL, record TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS service_logs (seq INTEGER PRIMARY KEY AUTOINCREMENT,service_id TEXT NOT NULL,time TEXT NOT NULL,kind TEXT NOT NULL,payload TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS service_logs_by_service ON service_logs(service_id,seq);`)
	return err
}
func (s *Store) ServiceRecords() ([]json.RawMessage, error) {
	rows, err := s.db.Query("SELECT record FROM services ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, json.RawMessage(b))
	}
	return out, rows.Err()
}
func (s *Store) SaveService(id, name string, record any) error {
	b, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT INTO services(id,name,record) VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET record=excluded.record", id, name, string(b))
	return err
}
func (s *Store) DeleteService(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("DELETE FROM services WHERE id=?", id); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM service_logs WHERE service_id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) ServiceEvent(id, kind string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT INTO service_logs(service_id,time,kind,payload) VALUES(?,?,?,?)", id, time.Now().UTC().Format(time.RFC3339Nano), kind, string(b))
	return err
}
func (s *Store) ServiceEvents(id string, after int, tail int) ([]Event, error) {
	query := "SELECT seq,kind,time,payload FROM service_logs WHERE service_id=? AND seq>? ORDER BY seq LIMIT 1000"
	args := []any{id, after}
	if tail >= 0 {
		query = "SELECT seq,kind,time,payload FROM (SELECT seq,kind,time,payload FROM service_logs WHERE service_id=? AND seq>? ORDER BY seq DESC LIMIT ?) ORDER BY seq"
		args = append(args, tail)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var b string
		if err := rows.Scan(&e.Seq, &e.Type, &e.Time, &b); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(b)
		out = append(out, e)
	}
	return out, rows.Err()
}

// A runtime restart never silently replays an interrupted task.
func (s *Store) InterruptRun(id string) error {
	_, err := s.db.Exec("UPDATE runs SET status='INTERRUPTED',ended_at=? WHERE id=? AND ended_at=''", time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}
