package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task230-signlang/internal/model"
)

// NextCorpusVersion returns the next version number for a sample's corpus.
func (s *Store) NextCorpusVersion(ctx context.Context, sampleID model.ID) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM corpus_versions WHERE sample_id=?`, sampleID).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n + 1, nil
}

// CreateCorpusVersion inserts a new corpus version. When status is frozen, the
// previous frozen/shared version for the same sample is marked superseded.
func (s *Store) CreateCorpusVersion(ctx context.Context, sampleID model.ID, version int, status, snapshot string) (*model.CorpusVersion, error) {
	if version < 1 {
		return nil, model.ErrInvalidArgument
	}
	cv := &model.CorpusVersion{
		ID:        model.NewID(),
		SampleID:  sampleID,
		Version:   version,
		Status:    status,
		Snapshot:  snapshot,
		CreatedAt: time.Now().UTC(),
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if status == model.CorpusFrozen {
		if _, err := tx.ExecContext(ctx,
			`UPDATE corpus_versions SET status=? WHERE sample_id=? AND status IN (?,?)`,
			model.CorpusSuperseded, sampleID, model.CorpusFrozen, model.CorpusShared); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO corpus_versions (id,sample_id,version,status,snapshot,created_at) VALUES (?,?,?,?,?,?)`,
		cv.ID, cv.SampleID, cv.Version, cv.Status, cv.Snapshot, cv.CreatedAt.Format(time.RFC3339)); err != nil {
		return nil, fmt.Errorf("insert corpus version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return cv, nil
}

// GetCorpusVersion fetches a corpus version by id.
func (s *Store) GetCorpusVersion(ctx context.Context, id model.ID) (*model.CorpusVersion, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,sample_id,version,status,snapshot,created_at FROM corpus_versions WHERE id=?`, id)
	return scanCorpus(row)
}

// ListCorpusVersions returns corpus versions for a sample ordered by version.
func (s *Store) ListCorpusVersions(ctx context.Context, sampleID model.ID) ([]*model.CorpusVersion, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,sample_id,version,status,snapshot,created_at FROM corpus_versions WHERE sample_id=? ORDER BY version ASC`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.CorpusVersion
	for rows.Next() {
		cv, err := scanCorpus(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, cv)
	}
	return out, rows.Err()
}

func scanCorpus(sc interface {
	Scan(dest ...any) error
}) (*model.CorpusVersion, error) {
	var cv model.CorpusVersion
	var ca string
	if err := sc.Scan(&cv.ID, &cv.SampleID, &cv.Version, &cv.Status, &cv.Snapshot, &ca); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	cv.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	return &cv, nil
}
