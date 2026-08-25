package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"task230-wasmcap/internal/model"
	"task230-wasmcap/internal/parser"
	"time"

	"modernc.org/sqlite"
	libsqlite "modernc.org/sqlite/lib"
)

func (s *Store) CreateModule(ctx context.Context, name, digest, source string) (*model.Module, error) {
	id := model.ID(s.id("mod"))
	ts := now()
	_, err := s.db.ExecContext(ctx, `INSERT INTO modules(id,name,digest,source,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, id, name, digest, source, model.ModuleReceived, ts, ts)
	if err != nil {
		// Concurrent submissions of an identical module description compute the
		// same digest and race on the UNIQUE(digest) constraint. Only one wins;
		// the rest must surface a uniform "duplicate resource" result rather
		// than leaking the raw database constraint error. Re-read the module
		// that actually owns the digest and return it alongside ErrDuplicate.
		if isUniqueConstraintError(err) {
			if existing, lookupErr := s.GetModuleByDigest(ctx, digest); lookupErr == nil {
				return existing, model.ErrDuplicate
			}
		}
		return nil, err
	}
	return &model.Module{ID: id, Name: name, Digest: digest, Source: source, Status: model.ModuleReceived, CreatedAt: parseTime(ts), UpdatedAt: parseTime(ts)}, nil
}

// isUniqueConstraintError reports whether err is a SQLite UNIQUE or PRIMARY KEY
// constraint violation raised by the modernc.org/sqlite driver. It matches by
// extended result code first (the driver exposes these via *sqlite.Error.Code)
// and falls back to a string check so a future driver shape still de-dupes.
func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	var serr *sqlite.Error
	if errors.As(err, &serr) {
		switch serr.Code() {
		case libsqlite.SQLITE_CONSTRAINT_UNIQUE, libsqlite.SQLITE_CONSTRAINT_PRIMARYKEY:
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed")
}

func (s *Store) GetModule(ctx context.Context, id model.ID) (*model.Module, error) {
	var m model.Module
	var created, updated string
	err := s.db.QueryRowContext(ctx, `SELECT id,name,digest,source,status,parse_version,created_at,updated_at FROM modules WHERE id=?`, id).Scan(&m.ID, &m.Name, &m.Digest, &m.Source, &m.Status, &m.ParseVersion, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	m.CreatedAt = parseTime(created)
	m.UpdatedAt = parseTime(updated)
	return &m, nil
}

func (s *Store) GetModuleByDigest(ctx context.Context, digest string) (*model.Module, error) {
	var m model.Module
	var created, updated string
	err := s.db.QueryRowContext(ctx, `SELECT id,name,digest,source,status,parse_version,created_at,updated_at FROM modules WHERE digest=?`, digest).Scan(&m.ID, &m.Name, &m.Digest, &m.Source, &m.Status, &m.ParseVersion, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	m.CreatedAt = parseTime(created)
	m.UpdatedAt = parseTime(updated)
	return &m, nil
}

func (s *Store) ListModules(ctx context.Context) ([]*model.Module, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,digest,source,status,parse_version,created_at,updated_at FROM modules ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Module
	for rows.Next() {
		var m model.Module
		var created, updated string
		if err := rows.Scan(&m.ID, &m.Name, &m.Digest, &m.Source, &m.Status, &m.ParseVersion, &created, &updated); err != nil {
			return nil, err
		}
		m.CreatedAt = parseTime(created)
		m.UpdatedAt = parseTime(updated)
		out = append(out, &m)
	}
	return out, rows.Err()
}

func (s *Store) SetModuleStatus(ctx context.Context, id model.ID, status string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE modules SET status=?,updated_at=? WHERE id=?`, status, now(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (s *Store) SaveParsed(ctx context.Context, id model.ID, p parser.Parsed) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM imports WHERE module_id=?`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM functions WHERE module_id=?`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM call_edges WHERE module_id=?`, id); err != nil {
		return err
	}
	for _, in := range p.Spec.Imports {
		if _, err = tx.Exec(`INSERT INTO imports(id,module_id,namespace,name,kind,capability) VALUES(?,?,?,?,?,?)`, s.id("imp"), id, in.Namespace, in.Name, in.Kind, in.Capability); err != nil {
			return err
		}
	}
	for _, fn := range p.Spec.Functions {
		exported, entry := 0, 0
		if fn.Exported {
			exported = 1
		}
		if fn.Entry {
			entry = 1
		}
		if _, err = tx.Exec(`INSERT INTO functions(id,module_id,name,exported,entry,digest) VALUES(?,?,?,?,?,?)`, s.id("fn"), id, fn.Name, exported, entry, p.Digest[:16]); err != nil {
			return err
		}
	}
	for _, edge := range p.Spec.Edges {
		targets := edge.Targets
		if edge.Kind != "indirect" {
			targets = []string{edge.To}
		}
		for _, to := range targets {
			if _, err = tx.Exec(`INSERT INTO call_edges(id,module_id,from_func,to_name,kind,site) VALUES(?,?,?,?,?,?)`, s.id("edge"), id, edge.From, to, edge.Kind, edge.Site); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(`UPDATE modules SET status=?,parse_version=parse_version+1,updated_at=? WHERE id=?`, model.ModuleParsed, now(), id)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Imports(ctx context.Context, id model.ID) ([]model.Import, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,module_id,namespace,name,kind,capability FROM imports WHERE module_id=? ORDER BY namespace,name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Import
	for rows.Next() {
		var x model.Import
		if err := rows.Scan(&x.ID, &x.ModuleID, &x.Namespace, &x.Name, &x.Kind, &x.Capability); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (s *Store) Functions(ctx context.Context, id model.ID) ([]model.Function, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,module_id,name,exported,entry,digest FROM functions WHERE module_id=? ORDER BY name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Function
	for rows.Next() {
		var x model.Function
		var exported, entry int
		if err := rows.Scan(&x.ID, &x.ModuleID, &x.Name, &exported, &entry, &x.Digest); err != nil {
			return nil, err
		}
		x.Exported = exported == 1
		x.Entry = entry == 1
		out = append(out, x)
	}
	return out, rows.Err()
}
func (s *Store) Edges(ctx context.Context, id model.ID) ([]model.Edge, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,module_id,from_func,to_name,kind,site FROM call_edges WHERE module_id=? ORDER BY from_func,to_name,site`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Edge
	for rows.Next() {
		var x model.Edge
		if err := rows.Scan(&x.ID, &x.ModuleID, &x.From, &x.To, &x.Kind, &x.Site); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func parseTime(value string) time.Time { t, _ := time.Parse(time.RFC3339Nano, value); return t }
