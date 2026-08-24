package corpus

import (
	"context"
	"encoding/json"

	"task230-signlang/internal/model"
	"task230-signlang/internal/store"
)

// Manager builds and freezes immutable corpus snapshots for a sample.
type Manager struct {
	st *store.Store
}

// New builds a corpus Manager.
func New(st *store.Store) *Manager { return &Manager{st: st} }

// BuildSnapshot assembles the current annotated state of a sample into a stable
// JSON payload. It is deterministic: segments are ordered by start frame so the
// same annotations always hash to the same snapshot.
func (m *Manager) BuildSnapshot(ctx context.Context, sampleID model.ID) (string, error) {
	sm, err := m.st.GetSample(ctx, sampleID)
	if err != nil {
		return "", err
	}
	segs, err := m.st.ListSegments(ctx, sampleID)
	if err != nil {
		return "", err
	}
	payload := map[string]any{
		"sample_id":  sm.ID,
		"name":       sm.Name,
		"language":   sm.Language,
		"frame_rate": sm.FrameRate,
		"segments":   segs,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Freeze publishes a new corpus version. When no explicit snapshot is supplied
// it is built from the current state. The previous frozen version for the
// sample is marked superseded (never overwritten).
func (m *Manager) Freeze(ctx context.Context, sampleID model.ID, explicitSnapshot string) (*model.CorpusVersion, error) {
	sm, err := m.st.GetSample(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	if sm.Status != model.SampleAnnotating && sm.Status != model.SampleAdjudicating {
		return nil, model.ErrBadTransition
	}
	snapshot := explicitSnapshot
	if snapshot == "" {
		snapshot, err = m.BuildSnapshot(ctx, sampleID)
		if err != nil {
			return nil, err
		}
	}
	ver, err := m.st.NextCorpusVersion(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	cv, err := m.st.CreateCorpusVersion(ctx, sampleID, ver, model.CorpusFrozen, snapshot)
	if err != nil {
		return nil, err
	}
	if err := m.st.UpdateSampleStatus(ctx, sampleID, model.SamplePublished); err != nil {
		return nil, err
	}
	return cv, nil
}

// Supersede marks the latest frozen version of a sample as superseded, making
// room for a newer revision produced after adjudication.
func (m *Manager) Supersede(ctx context.Context, sampleID model.ID, replacementSnapshot string) (*model.CorpusVersion, error) {
	ver, err := m.st.NextCorpusVersion(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	snapshot := replacementSnapshot
	if snapshot == "" {
		snapshot, err = m.BuildSnapshot(ctx, sampleID)
		if err != nil {
			return nil, err
		}
	}
	cv, err := m.st.CreateCorpusVersion(ctx, sampleID, ver, model.CorpusFrozen, snapshot)
	if err != nil {
		return nil, err
	}
	return cv, nil
}
