package store

import (
	"context"
	"database/sql"
	"fmt"
	_ "modernc.org/sqlite"
	"sync/atomic"
	"time"
)

type Store struct {
	db  *sql.DB
	seq uint64
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	for _, stmt := range schema() {
		if _, err := db.Exec(stmt); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("migrate: %w", err)
		}
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }
func (s *Store) DB() *sql.DB  { return s.db }
func (s *Store) id(prefix string) string {
	n := atomic.AddUint64(&s.seq, 1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), n)
}
func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (s *Store) Recover(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE analyses SET status='failed', summary='recovered after interrupted run' WHERE status='running'`); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE modules SET status='sealed' WHERE id IN (SELECT module_id FROM analyses WHERE status='failed')`)
	return err
}

func schema() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS modules (id TEXT PRIMARY KEY, name TEXT NOT NULL, digest TEXT NOT NULL UNIQUE, source TEXT NOT NULL, status TEXT NOT NULL, parse_version INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS imports (id TEXT PRIMARY KEY, module_id TEXT NOT NULL REFERENCES modules(id), namespace TEXT NOT NULL, name TEXT NOT NULL, kind TEXT NOT NULL, capability TEXT NOT NULL, UNIQUE(module_id, namespace, name))`,
		`CREATE TABLE IF NOT EXISTS functions (id TEXT PRIMARY KEY, module_id TEXT NOT NULL REFERENCES modules(id), name TEXT NOT NULL, exported INTEGER NOT NULL, entry INTEGER NOT NULL, digest TEXT NOT NULL, UNIQUE(module_id, name))`,
		`CREATE TABLE IF NOT EXISTS call_edges (id TEXT PRIMARY KEY, module_id TEXT NOT NULL REFERENCES modules(id), from_func TEXT NOT NULL, to_name TEXT NOT NULL, kind TEXT NOT NULL, site TEXT NOT NULL, UNIQUE(module_id, from_func, to_name, kind, site))`,
		`CREATE TABLE IF NOT EXISTS policies (id TEXT PRIMARY KEY, module_id TEXT NOT NULL REFERENCES modules(id), version INTEGER NOT NULL, allow_json TEXT NOT NULL, deny_json TEXT NOT NULL, reject_unknown INTEGER NOT NULL, status TEXT NOT NULL, created_at TEXT NOT NULL, UNIQUE(module_id, version))`,
		`CREATE TABLE IF NOT EXISTS analyses (id TEXT PRIMARY KEY, module_id TEXT NOT NULL REFERENCES modules(id), policy_version INTEGER NOT NULL, status TEXT NOT NULL, reachable_json TEXT NOT NULL DEFAULT '[]', capability_json TEXT NOT NULL DEFAULT '[]', summary TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS findings (id TEXT PRIMARY KEY, module_id TEXT NOT NULL REFERENCES modules(id), analysis_id TEXT NOT NULL REFERENCES analyses(id), capability TEXT NOT NULL, kind TEXT NOT NULL, path_json TEXT NOT NULL, status TEXT NOT NULL, explanation TEXT NOT NULL, created_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS proofs (id TEXT PRIMARY KEY, module_id TEXT NOT NULL REFERENCES modules(id), policy_version INTEGER NOT NULL, version INTEGER NOT NULL, status TEXT NOT NULL, root_hash TEXT NOT NULL, document TEXT NOT NULL, created_at TEXT NOT NULL, UNIQUE(module_id, version))`,
		`CREATE INDEX IF NOT EXISTS idx_imports_module ON imports(module_id)`,
		`CREATE INDEX IF NOT EXISTS idx_functions_module ON functions(module_id)`,
		`CREATE INDEX IF NOT EXISTS idx_edges_module ON call_edges(module_id)`,
		`CREATE INDEX IF NOT EXISTS idx_findings_module ON findings(module_id)`,
	}
}
