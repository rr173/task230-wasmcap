package store

import (
	"context"
	"fmt"
	"time"

	"task230-signlang/internal/model"
)

// CreateOpinion records an annotator's stance on a contested segment.
func (s *Store) CreateOpinion(ctx context.Context, segmentID, authorID model.ID, startFrame, endFrame int, semantic, rationale string) (*model.Opinion, error) {
	if _, err := s.GetSegment(ctx, segmentID); err != nil {
		return nil, err
	}
	op := &model.Opinion{
		ID:         model.NewID(),
		SegmentID:  segmentID,
		AuthorID:   authorID,
		StartFrame: startFrame,
		EndFrame:   endFrame,
		Semantic:   semantic,
		Rationale:  rationale,
		Status:     model.OpinionSubmitted,
		CreatedAt:  time.Now().UTC(),
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO opinions (id,segment_id,author_id,start_frame,end_frame,semantic,rationale,status,created_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		op.ID, op.SegmentID, op.AuthorID, op.StartFrame, op.EndFrame, op.Semantic, op.Rationale, op.Status, op.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("insert opinion: %w", err)
	}
	return op, nil
}

// ListOpinions returns opinions for a segment ordered by creation time.
func (s *Store) ListOpinions(ctx context.Context, segmentID model.ID) ([]*model.Opinion, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,segment_id,author_id,start_frame,end_frame,semantic,rationale,status,created_at FROM opinions WHERE segment_id=? ORDER BY created_at ASC`, segmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Opinion
	for rows.Next() {
		var op model.Opinion
		var ca string
		if err := rows.Scan(&op.ID, &op.SegmentID, &op.AuthorID, &op.StartFrame, &op.EndFrame, &op.Semantic, &op.Rationale, &op.Status, &ca); err != nil {
			return nil, err
		}
		op.CreatedAt, _ = time.Parse(time.RFC3339, ca)
		out = append(out, &op)
	}
	return out, rows.Err()
}

// SetOpinionStatus flips an opinion's status (e.g. conflict / adjudicated).
func (s *Store) SetOpinionStatus(ctx context.Context, id model.ID, status string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE opinions SET status=? WHERE id=?`, status, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// CreateAdjudication persists the binding decision for a conflict.
func (s *Store) CreateAdjudication(ctx context.Context, segmentID, chosenOpID model.ID, adjudicator string, startFrame, endFrame int, semantic, rationale string) (*model.Adjudication, error) {
	if adjudicator == "" {
		return nil, model.ErrInvalidArgument
	}
	if _, err := s.GetSegment(ctx, segmentID); err != nil {
		return nil, err
	}
	adj := &model.Adjudication{
		ID:           model.NewID(),
		SegmentID:    segmentID,
		ChosenOpID:   chosenOpID,
		Adjudicator:  adjudicator,
		StartFrame:   startFrame,
		EndFrame:     endFrame,
		Semantic:     semantic,
		Rationale:    rationale,
		CreatedAt:    time.Now().UTC(),
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO adjudications (id,segment_id,chosen_opinion_id,adjudicator,start_frame,end_frame,semantic,rationale,created_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		adj.ID, adj.SegmentID, adj.ChosenOpID, adj.Adjudicator, adj.StartFrame, adj.EndFrame, adj.Semantic, adj.Rationale, adj.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("insert adjudication: %w", err)
	}
	return adj, nil
}

// ListAdjudications returns adjudications for a segment.
func (s *Store) ListAdjudications(ctx context.Context, segmentID model.ID) ([]*model.Adjudication, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,segment_id,chosen_opinion_id,adjudicator,start_frame,end_frame,semantic,rationale,created_at FROM adjudications WHERE segment_id=? ORDER BY created_at ASC`, segmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Adjudication
	for rows.Next() {
		var adj model.Adjudication
		var ca string
		if err := rows.Scan(&adj.ID, &adj.SegmentID, &adj.ChosenOpID, &adj.Adjudicator, &adj.StartFrame, &adj.EndFrame, &adj.Semantic, &adj.Rationale, &ca); err != nil {
			return nil, err
		}
		adj.CreatedAt, _ = time.Parse(time.RFC3339, ca)
		out = append(out, &adj)
	}
	return out, rows.Err()
}
