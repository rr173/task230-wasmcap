package store

import (
	"context"
	"database/sql"
)

// FindingSummary gives operators a compact view of unresolved evidence without
// loading every path document into the HTTP response.
type FindingSummary struct {
	Open         int            `json:"open"`
	Acknowledged int            `json:"acknowledged"`
	Suppressed   int            `json:"suppressed"`
	ByKind       map[string]int `json:"by_kind"`
}

func (s *Store) FindingSummary(ctx context.Context, moduleID string) (FindingSummary, error) {
	result := FindingSummary{ByKind: map[string]int{}}
	rows, err := s.db.QueryContext(ctx, `SELECT status,kind,COUNT(*) FROM findings WHERE module_id=? GROUP BY status,kind`, moduleID)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var status, kind string
		var count int
		if err := rows.Scan(&status, &kind, &count); err != nil {
			return result, err
		}
		result.ByKind[kind] += count
		switch status {
		case "open":
			result.Open += count
		case "acknowledged":
			result.Acknowledged += count
		case "suppressed":
			result.Suppressed += count
		}
	}
	return result, rows.Err()
}

func (s *Store) ProofExists(ctx context.Context, moduleID, rootHash string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM proofs WHERE module_id=? AND root_hash=?`, moduleID, rootHash).Scan(&count)
	return count > 0, err
}
func (s *Store) ModuleTableCount(ctx context.Context, table string) (int, error) {
	allowed := map[string]bool{"modules": true, "imports": true, "functions": true, "call_edges": true, "policies": true, "analyses": true, "findings": true, "proofs": true}
	if !allowed[table] {
		return 0, sql.ErrNoRows
	}
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count)
	return count, err
}
