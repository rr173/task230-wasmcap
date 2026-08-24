package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task230-signlang/internal/model"
)

// CreateSegment proposes a new gesture segment boundary. Boundary sanity
// (start<end, within frame range, known author) is enforced by the service
// layer; the store persists what it is given.
func (s *Store) CreateSegment(ctx context.Context, sampleID, authorID model.ID, startFrame, endFrame int, semantic string, nonHand bool) (*model.GestureSegment, error) {
	if semantic == "" {
		return nil, model.ErrInvalidArgument
	}
	if _, err := s.GetSample(ctx, sampleID); err != nil {
		return nil, err
	}
	gs := &model.GestureSegment{
		ID:         model.NewID(),
		SampleID:   sampleID,
		AuthorID:   authorID,
		StartFrame: startFrame,
		EndFrame:   endFrame,
		Semantic:   semantic,
		NonHand:    nonHand,
		Status:     model.SegCandidate,
		Version:    1,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO gesture_segments (id,sample_id,author_id,start_frame,end_frame,semantic,non_hand,overlap,status,version,created_at,updated_at)
		 VALUES (?,?,?,?,?,?,?,0,?,?,?,?)`,
		gs.ID, gs.SampleID, gs.AuthorID, gs.StartFrame, gs.EndFrame, gs.Semantic, boolToInt(gs.NonHand), gs.Status, gs.Version,
		gs.CreatedAt.Format(time.RFC3339), gs.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("insert segment: %w", err)
	}
	return gs, nil
}

// GetSegment fetches a segment by id.
func (s *Store) GetSegment(ctx context.Context, id model.ID) (*model.GestureSegment, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,sample_id,author_id,start_frame,end_frame,semantic,non_hand,overlap,status,version,created_at,updated_at
		 FROM gesture_segments WHERE id=?`, id)
	return scanSegment(row)
}

// ListSegments returns segments for a sample ordered by start frame.
func (s *Store) ListSegments(ctx context.Context, sampleID model.ID) ([]*model.GestureSegment, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,sample_id,author_id,start_frame,end_frame,semantic,non_hand,overlap,status,version,created_at,updated_at
		 FROM gesture_segments WHERE sample_id=? ORDER BY start_frame ASC`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.GestureSegment
	for rows.Next() {
		gs, err := scanSegment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, gs)
	}
	return out, rows.Err()
}

// UpdateSegmentStatus flips the lifecycle status and bumps the version.
func (s *Store) UpdateSegmentStatus(ctx context.Context, id model.ID, status string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE gesture_segments SET status=?, version=version+1, updated_at=? WHERE id=?`,
		status, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// MarkSegmentOverlap sets the overlap flag (used when two segments intersect).
func (s *Store) MarkSegmentOverlap(ctx context.Context, id model.ID, overlap bool) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE gesture_segments SET overlap=?, updated_at=? WHERE id=?`, boolToInt(overlap), time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

func scanSegment(sc interface {
	Scan(dest ...any) error
}) (*model.GestureSegment, error) {
	var gs model.GestureSegment
	var ca, ua, nonHand, overlap string
	if err := sc.Scan(&gs.ID, &gs.SampleID, &gs.AuthorID, &gs.StartFrame, &gs.EndFrame, &gs.Semantic, &nonHand, &overlap, &gs.Status, &gs.Version, &ca, &ua); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	gs.NonHand = nonHand == "1"
	gs.Overlap = overlap == "1"
	gs.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	gs.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	return &gs, nil
}
