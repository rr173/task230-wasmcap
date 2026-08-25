package store

import (
	"context"
	"database/sql"
	"task230-wasmcap/internal/model"
)

func (s *Store) CreateAnalysis(ctx context.Context, moduleID model.ID, policyVersion int) (*model.Analysis, error) {
	id := model.ID(s.id("ana"))
	ts := now()
	_, err := s.db.ExecContext(ctx, `INSERT INTO analyses(id,module_id,policy_version,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, id, moduleID, policyVersion, model.AnalysisPending, ts, ts)
	if err != nil {
		return nil, err
	}
	return &model.Analysis{ID: id, ModuleID: moduleID, PolicyVersion: policyVersion, Status: model.AnalysisPending}, nil
}
func (s *Store) MarkAnalysisRunning(ctx context.Context, id model.ID) error {
	res, err := s.db.ExecContext(ctx, `UPDATE analyses SET status=?,updated_at=? WHERE id=? AND status=?`, model.AnalysisRunning, now(), id, model.AnalysisPending)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrAnalysisBusy
	}
	return nil
}
func (s *Store) FinishAnalysis(ctx context.Context, id model.ID, status, reachable, capabilities, summary string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE analyses SET status=?,reachable_json=?,capability_json=?,summary=?,updated_at=? WHERE id=?`, status, reachable, capabilities, summary, now(), id)
	return err
}
func (s *Store) GetAnalysis(ctx context.Context, id model.ID) (*model.Analysis, error) {
	var a model.Analysis
	err := s.db.QueryRowContext(ctx, `SELECT id,module_id,policy_version,status,reachable_json,capability_json,summary FROM analyses WHERE id=?`, id).Scan(&a.ID, &a.ModuleID, &a.PolicyVersion, &a.Status, &a.ReachableJSON, &a.CapabilityJSON, &a.Summary)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return &a, err
}
func (s *Store) LatestAnalysis(ctx context.Context, moduleID model.ID) (*model.Analysis, error) {
	var a model.Analysis
	err := s.db.QueryRowContext(ctx, `SELECT id,module_id,policy_version,status,reachable_json,capability_json,summary FROM analyses WHERE module_id=? ORDER BY created_at DESC LIMIT 1`, moduleID).Scan(&a.ID, &a.ModuleID, &a.PolicyVersion, &a.Status, &a.ReachableJSON, &a.CapabilityJSON, &a.Summary)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return &a, err
}
func (s *Store) CreateFinding(ctx context.Context, f model.Finding) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO findings(id,module_id,analysis_id,capability,kind,path_json,status,explanation,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, f.ID, f.ModuleID, f.AnalysisID, f.Capability, f.Kind, f.PathJSON, f.Status, f.Explanation, now())
	return err
}
func (s *Store) ListFindings(ctx context.Context, moduleID model.ID) ([]model.Finding, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,module_id,analysis_id,capability,kind,path_json,status,explanation FROM findings WHERE module_id=? ORDER BY created_at DESC,id`, moduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Finding
	for rows.Next() {
		var f model.Finding
		if err := rows.Scan(&f.ID, &f.ModuleID, &f.AnalysisID, &f.Capability, &f.Kind, &f.PathJSON, &f.Status, &f.Explanation); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
// DeleteFindingsByModule discards the findings a module accumulated under
// earlier analyses. Each analysis run owns the findings produced by the then
// active policy; superseded findings must not linger and surface in later
// listings or proofs, where they would misrepresent the current policy.
func (s *Store) DeleteFindingsByModule(ctx context.Context, moduleID model.ID) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM findings WHERE module_id=?`, moduleID)
	return err
}
func (s *Store) UpdateFindingStatus(ctx context.Context, id model.ID, status string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE findings SET status=? WHERE id=?`, status, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
