package store

import (
	"context"
	"database/sql"
	"task230-wasmcap/internal/model"
)

func (s *Store) CreateProof(ctx context.Context, moduleID model.ID, policyVersion int, document, rootHash string) (*model.Proof, error) {
	var version int
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0)+1 FROM proofs WHERE module_id=?`, moduleID).Scan(&version)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`UPDATE proofs SET status=? WHERE module_id=? AND status=?`, model.ProofSuperseded, moduleID, model.ProofPublished); err != nil {
		return nil, err
	}
	id := model.ID(s.id("proof"))
	ts := now()
	if _, err = tx.Exec(`INSERT INTO proofs(id,module_id,policy_version,version,status,root_hash,document,created_at) VALUES(?,?,?,?,?,?,?,?)`, id, moduleID, policyVersion, version, model.ProofPublished, rootHash, document, ts); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &model.Proof{ID: id, ModuleID: moduleID, PolicyVersion: policyVersion, Version: version, Status: model.ProofPublished, RootHash: rootHash, Document: document, CreatedAt: parseTime(ts)}, nil
}
func (s *Store) ListProofs(ctx context.Context, moduleID model.ID) ([]model.Proof, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,module_id,policy_version,version,status,root_hash,document,created_at FROM proofs WHERE module_id=? ORDER BY version DESC`, moduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Proof
	for rows.Next() {
		var p model.Proof
		var ts string
		if err := rows.Scan(&p.ID, &p.ModuleID, &p.PolicyVersion, &p.Version, &p.Status, &p.RootHash, &p.Document, &ts); err != nil {
			return nil, err
		}
		p.CreatedAt = parseTime(ts)
		out = append(out, p)
	}
	return out, rows.Err()
}
func (s *Store) GetProof(ctx context.Context, id model.ID) (*model.Proof, error) {
	var p model.Proof
	var ts string
	err := s.db.QueryRowContext(ctx, `SELECT id,module_id,policy_version,version,status,root_hash,document,created_at FROM proofs WHERE id=?`, id).Scan(&p.ID, &p.ModuleID, &p.PolicyVersion, &p.Version, &p.Status, &p.RootHash, &p.Document, &ts)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	p.CreatedAt = parseTime(ts)
	return &p, err
}
func (s *Store) Stats(ctx context.Context) (map[string]int, error) {
	out := map[string]int{}
	for _, name := range []string{"modules", "imports", "functions", "call_edges", "policies", "analyses", "findings", "proofs"} {
		var n int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+name).Scan(&n); err != nil {
			return nil, err
		}
		out[name] = n
	}
	if summary, err := s.FindingSummary(ctx, ""); err == nil {
		out["open_findings"] = summary.Open
	}
	return out, nil
}
