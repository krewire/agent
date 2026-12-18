// Package store manages isolated SQLite persistence for Krewire Agent sessions and messages
// using go.krewire.com/data/orm and go.krewire.com/data/sqlite.
package assistant

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.krewire.com/data/orm"
	"go.krewire.com/data/sqlite"
)

// Session represents a Business or Coding Assistant conversation thread.
type Session struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Mode      string `json:"mode"`
	CreatedAt string `json:"created_at"`
}

// Message represents a single persisted user or assistant turn.
type Message struct {
	ID        int64  `json:"id"`
	SessionID string `json:"session_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// Store wraps an isolated *orm.DB instance backed by SQLite.
type Store struct {
	db *orm.DB
}

// OpenStore initializes the isolated SQLite ORM store at dbPath and runs schema migrations.
func OpenStore(ctx context.Context, dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("store: mkdir %s: %w", filepath.Dir(dbPath), err)
		}
	}

	db, err := sqlite.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("store: open sqlite: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the underlying ORM database handle.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS agent_sessions (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			mode TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS agent_messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TEXT NOT NULL,
			FOREIGN KEY (session_id) REFERENCES agent_sessions(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_agent_messages_session ON agent_messages(session_id, id)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("store: migrate: %w", err)
		}
	}
	return nil
}

// CreateSession inserts a new assistant session.
func (s *Store) CreateSession(ctx context.Context, id, title, mode string) (Session, error) {
	if title == "" {
		title = "New Assistant Session"
	}
	if mode == "" {
		mode = "hybrid"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(ctx,
		`INSERT INTO agent_sessions (id, title, mode, created_at) VALUES (?, ?, ?, ?)`,
		id, title, mode, now,
	)
	if err != nil {
		return Session{}, fmt.Errorf("store: create session: %w", err)
	}
	return Session{ID: id, Title: title, Mode: mode, CreatedAt: now}, nil
}

// ListSessions returns the most recent assistant sessions.
func (s *Store) ListSessions(ctx context.Context, limit int) ([]Session, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(ctx,
		`SELECT id, title, mode, created_at FROM agent_sessions ORDER BY created_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("store: list sessions: %w", err)
	}
	defer rows.Close()

	var out []Session
	for rows.Next() {
		var sess Session
		if err := rows.Scan(&sess.ID, &sess.Title, &sess.Mode, &sess.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: scan session: %w", err)
		}
		out = append(out, sess)
	}
	return out, rows.Err()
}

// AppendMessage records a conversation turn under sessionID.
func (s *Store) AppendMessage(ctx context.Context, sessionID, role, content string) (Message, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(ctx,
		`INSERT INTO agent_messages (session_id, role, content, created_at) VALUES (?, ?, ?, ?)`,
		sessionID, role, content, now,
	)
	if err != nil {
		return Message{}, fmt.Errorf("store: append message: %w", err)
	}
	id, _ := res.LastInsertId()
	return Message{
		ID:        id,
		SessionID: sessionID,
		Role:      role,
		Content:   content,
		CreatedAt: now,
	}, nil
}

// ListMessages returns chronological messages for sessionID.
func (s *Store) ListMessages(ctx context.Context, sessionID string) ([]Message, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, session_id, role, content, created_at FROM agent_messages WHERE session_id = ? ORDER BY id ASC`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("store: list messages: %w", err)
	}
	defer rows.Close()

	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: scan message: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
