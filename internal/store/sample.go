package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task230-signlang/internal/model"
)

// CreateSample inserts a new video sample in importing state.
func (s *Store) CreateSample(ctx context.Context, name, language string, frameRate, frameCount int, source string) (*model.Sample, error) {
	if name == "" || language == "" || frameRate <= 0 || frameCount <= 0 {
		return nil, model.ErrInvalidArgument
	}
	id := model.NewID()
	now := time.Now().UTC()
	sm := &model.Sample{
		ID:         id,
		Name:       name,
		Language:   language,
		FrameRate:  frameRate,
		FrameCount: frameCount,
		Source:     source,
		Status:     model.SampleImporting,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO samples (id,name,language,frame_rate,frame_count,source,status,created_at,updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		sm.ID, sm.Name, sm.Language, sm.FrameRate, sm.FrameCount, sm.Source, sm.Status,
		sm.CreatedAt.Format(time.RFC3339), sm.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("insert sample: %w", err)
	}
	return sm, nil
}

// GetSample fetches a sample by id.
func (s *Store) GetSample(ctx context.Context, id model.ID) (*model.Sample, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,name,language,frame_rate,frame_count,source,status,created_at,updated_at FROM samples WHERE id=?`, id)
	return scanSample(row)
}

// ListSamples returns samples ordered by creation time.
func (s *Store) ListSamples(ctx context.Context) ([]*model.Sample, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,name,language,frame_rate,frame_count,source,status,created_at,updated_at FROM samples ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Sample
	for rows.Next() {
		sm, err := scanSample(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sm)
	}
	return out, rows.Err()
}

// UpdateSampleStatus transitions a sample to a new status.
func (s *Store) UpdateSampleStatus(ctx context.Context, id model.ID, status string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE samples SET status=?, updated_at=? WHERE id=?`, status, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

func scanSample(s interface {
	Scan(dest ...any) error
}) (*model.Sample, error) {
	var sm model.Sample
	var ca, ua string
	if err := s.Scan(&sm.ID, &sm.Name, &sm.Language, &sm.FrameRate, &sm.FrameCount, &sm.Source, &sm.Status, &ca, &ua); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	sm.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	sm.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	return &sm, nil
}

// AddSpeaker registers a speaker for a sample.
func (s *Store) AddSpeaker(ctx context.Context, sampleID model.ID, label, role string) (*model.Speaker, error) {
	if label == "" {
		return nil, model.ErrInvalidArgument
	}
	if _, err := s.GetSample(ctx, sampleID); err != nil {
		return nil, err
	}
	sp := &model.Speaker{ID: model.NewID(), SampleID: sampleID, Label: label, Role: role, CreatedAt: time.Now().UTC()}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO speakers (id,sample_id,label,role,created_at) VALUES (?,?,?,?,?)`,
		sp.ID, sp.SampleID, sp.Label, sp.Role, sp.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	return sp, nil
}

// ListSpeakers returns speakers for a sample.
func (s *Store) ListSpeakers(ctx context.Context, sampleID model.ID) ([]*model.Speaker, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,sample_id,label,role,created_at FROM speakers WHERE sample_id=? ORDER BY label ASC`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Speaker
	for rows.Next() {
		var sp model.Speaker
		var ca string
		if err := rows.Scan(&sp.ID, &sp.SampleID, &sp.Label, &sp.Role, &ca); err != nil {
			return nil, err
		}
		sp.CreatedAt, _ = time.Parse(time.RFC3339, ca)
		out = append(out, &sp)
	}
	return out, rows.Err()
}

// ImportFrame adds a frame idempotently. Re-importing the same (sample, index)
// is a no-op returning the existing frame.
func (s *Store) ImportFrame(ctx context.Context, sampleID model.ID, index int, ts float64, hash string, hasHands bool, note string) (*model.Frame, error) {
	if index < 0 {
		return nil, model.ErrInvalidArgument
	}
	sm, err := s.GetSample(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	if sm.Status != model.SampleImporting && sm.Status != model.SampleAnnotating {
		return nil, model.ErrBadTransition
	}
	// Idempotent lookup by (sample, idx).
	exist, err := s.GetFrame(ctx, sampleID, index)
	if err == nil && exist != nil {
		return exist, nil
	}
	if !model.IsNotFound(err) && err != nil {
		return nil, err
	}
	if index >= sm.FrameCount {
		return nil, model.ErrOutOfRange
	}
	fr := &model.Frame{ID: model.NewID(), SampleID: sampleID, Index: index, Timestamp: ts, Hash: hash, HasHands: hasHands, Note: note, CreatedAt: time.Now().UTC()}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO frames (id,sample_id,idx,ts,hash,has_hands,note,created_at) VALUES (?,?,?,?,?,?,?,?)`,
		fr.ID, fr.SampleID, fr.Index, fr.Timestamp, fr.Hash, boolToInt(fr.HasHands), fr.Note, fr.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	return fr, nil
}

// GetFrame returns the frame at a given sample index.
func (s *Store) GetFrame(ctx context.Context, sampleID model.ID, index int) (*model.Frame, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,sample_id,idx,ts,hash,has_hands,note,created_at FROM frames WHERE sample_id=? AND idx=?`, sampleID, index)
	var fr model.Frame
	var ca, hasHands string
	if err := row.Scan(&fr.ID, &fr.SampleID, &fr.Index, &fr.Timestamp, &fr.Hash, &hasHands, &fr.Note, &ca); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	fr.HasHands = hasHands == "1"
	fr.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	return &fr, nil
}

// ListFrames returns frames for a sample ordered by index.
func (s *Store) ListFrames(ctx context.Context, sampleID model.ID) ([]*model.Frame, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,sample_id,idx,ts,hash,has_hands,note,created_at FROM frames WHERE sample_id=? ORDER BY idx ASC`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Frame
	for rows.Next() {
		var fr model.Frame
		var ca, hasHands string
		if err := rows.Scan(&fr.ID, &fr.SampleID, &fr.Index, &fr.Timestamp, &fr.Hash, &hasHands, &fr.Note, &ca); err != nil {
			return nil, err
		}
		fr.HasHands = hasHands == "1"
		fr.CreatedAt, _ = time.Parse(time.RFC3339, ca)
		out = append(out, &fr)
	}
	return out, rows.Err()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
