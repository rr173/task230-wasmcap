package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"task230-signlang/internal/model"
)

// Store is the SQLite-backed persistence layer. It owns the connection and all
// CRUD for samples, frames, gestures, opinions, adjudications and corpus
// versions. The service layer orchestrates cross-entity invariants.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at dbPath and applies the schema.
func Open(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // serialize writes; SQLite single-writer friendly
	if _, err := db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set wal: %w", err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=ON;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set fk: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close releases the underlying connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// DB exposes the raw connection for helpers that need transactions.
func (s *Store) DB() *sql.DB { return s.db }

// migrate creates all tables idempotently.
func (s *Store) migrate() error {
	schema := []string{
		`CREATE TABLE IF NOT EXISTS samples (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			language TEXT NOT NULL,
			frame_rate INTEGER NOT NULL,
			frame_count INTEGER NOT NULL,
			source TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS speakers (
			id TEXT PRIMARY KEY,
			sample_id TEXT NOT NULL REFERENCES samples(id),
			label TEXT NOT NULL,
			role TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS frames (
			id TEXT PRIMARY KEY,
			sample_id TEXT NOT NULL REFERENCES samples(id),
			idx INTEGER NOT NULL,
			ts REAL NOT NULL,
			hash TEXT NOT NULL,
			has_hands INTEGER NOT NULL DEFAULT 0,
			note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			UNIQUE(sample_id, idx)
		);`,
		`CREATE TABLE IF NOT EXISTS gesture_segments (
			id TEXT PRIMARY KEY,
			sample_id TEXT NOT NULL REFERENCES samples(id),
			author_id TEXT NOT NULL,
			start_frame INTEGER NOT NULL,
			end_frame INTEGER NOT NULL,
			semantic TEXT NOT NULL,
			non_hand INTEGER NOT NULL DEFAULT 0,
			overlap INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL,
			version INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS opinions (
			id TEXT PRIMARY KEY,
			segment_id TEXT NOT NULL REFERENCES gesture_segments(id),
			author_id TEXT NOT NULL,
			start_frame INTEGER NOT NULL,
			end_frame INTEGER NOT NULL,
			semantic TEXT NOT NULL,
			rationale TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS adjudications (
			id TEXT PRIMARY KEY,
			segment_id TEXT NOT NULL REFERENCES gesture_segments(id),
			chosen_opinion_id TEXT NOT NULL,
			adjudicator TEXT NOT NULL,
			start_frame INTEGER NOT NULL,
			end_frame INTEGER NOT NULL,
			semantic TEXT NOT NULL,
			rationale TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS corpus_versions (
			id TEXT PRIMARY KEY,
			sample_id TEXT NOT NULL REFERENCES samples(id),
			version INTEGER NOT NULL,
			status TEXT NOT NULL,
			snapshot TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			UNIQUE(sample_id, version)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_frames_sample ON frames(sample_id);
		CREATE INDEX IF NOT EXISTS idx_seg_sample ON gesture_segments(sample_id);
		CREATE INDEX IF NOT EXISTS idx_op_segment ON opinions(segment_id);
		CREATE INDEX IF NOT EXISTS idx_corpus_sample ON corpus_versions(sample_id);`,
	}
	for _, stmt := range schema {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("exec schema: %w", err)
		}
	}
	return nil
}

// nowISO returns the current time in RFC3339 with the Asia/Shanghai offset.
func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// Recover is intentionally a no-op reconciliation placeholder for samples that
// were left mid-import. The workbench's idempotent frame import and frozen
// corpus guarantee mean no dangling in-memory state must be rebuilt; callers
// may still invoke it after restart to refresh derived caches.
func (s *Store) Recover(ctx context.Context) error {
	// Promote any sample stuck in importing with all frames present to annotating.
	_, err := s.db.ExecContext(ctx, `UPDATE samples SET status = ?, updated_at = ?
		WHERE status = ? AND frame_count > 0 AND id IN (
			SELECT sample_id FROM frames GROUP BY sample_id HAVING COUNT(*) >= frame_count
		)`, model.SampleAnnotating, nowISO(), model.SampleImporting)
	return err
}
