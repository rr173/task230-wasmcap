package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"task230-wasmcap/internal/model"
)

func (s *Store) CreatePolicy(ctx context.Context, moduleID model.ID, allow, deny []string, reject bool) (*model.Policy, error) {
	version, err := s.nextPolicyVersion(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	a, _ := json.Marshal(allow)
	d, _ := json.Marshal(deny)
	id := model.ID(s.id("pol"))
	_, err = s.db.ExecContext(ctx, `INSERT INTO policies(id,module_id,version,allow_json,deny_json,reject_unknown,status,created_at) VALUES(?,?,?,?,?,?,?,?)`, id, moduleID, version, string(a), string(d), boolInt(reject), model.PolicyDraft, now())
	if err != nil {
		return nil, err
	}
	return &model.Policy{ID: id, ModuleID: moduleID, Version: version, Allow: allow, Deny: deny, RejectUnknown: reject, Status: model.PolicyDraft}, nil
}

func (s *Store) ActivatePolicy(ctx context.Context, id model.ID) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var moduleID model.ID
	var status string
	if err = tx.QueryRow(`SELECT module_id,status FROM policies WHERE id=?`, id).Scan(&moduleID, &status); err == sql.ErrNoRows {
		return model.ErrNotFound
	}
	if err != nil {
		return err
	}
	if status == model.PolicySuperseded {
		return model.ErrBadTransition
	}
	if _, err = tx.Exec(`UPDATE policies SET status=? WHERE module_id=? AND status=?`, model.PolicySuperseded, moduleID, model.PolicyActive); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE policies SET status=? WHERE id=?`, model.PolicyActive, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetActivePolicy(ctx context.Context, moduleID model.ID) (*model.Policy, error) {
	return s.policyByQuery(ctx, `SELECT id,module_id,version,allow_json,deny_json,reject_unknown,status FROM policies WHERE module_id=? AND status=? ORDER BY version DESC LIMIT 1`, moduleID, model.PolicyActive)
}
func (s *Store) ListPolicies(ctx context.Context, moduleID model.ID) ([]model.Policy, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,module_id,version,allow_json,deny_json,reject_unknown,status FROM policies WHERE module_id=? ORDER BY version DESC`, moduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Policy
	for rows.Next() {
		p, err := scanPolicy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *Store) policyByQuery(ctx context.Context, q string, args ...any) (*model.Policy, error) {
	row := s.db.QueryRowContext(ctx, q, args...)
	p, err := scanPolicy(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrPolicyMissing
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

type scanner interface{ Scan(...any) error }

func scanPolicy(sc scanner) (*model.Policy, error) {
	var p model.Policy
	var allow, deny string
	var reject int
	if err := sc.Scan(&p.ID, &p.ModuleID, &p.Version, &allow, &deny, &reject, &p.Status); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(allow), &p.Allow); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(deny), &p.Deny); err != nil {
		return nil, err
	}
	p.RejectUnknown = reject == 1
	return &p, nil
}
func (s *Store) nextPolicyVersion(ctx context.Context, id model.ID) (int, error) {
	var v sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT MAX(version) FROM policies WHERE module_id=?`, id).Scan(&v)
	if err != nil {
		return 0, err
	}
	if !v.Valid {
		return 1, nil
	}
	return int(v.Int64) + 1, nil
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
