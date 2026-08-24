package sample

import (
	"context"
	"crypto/sha256"
	"fmt"

	"task230-signlang/internal/model"
	"task230-signlang/internal/store"
)

// Manager encapsulates sample/frame business rules on top of the store.
type Manager struct {
	st *store.Store
}

// New builds a sample Manager.
func New(st *store.Store) *Manager { return &Manager{st: st} }

// Import creates a sample and bulk-imports frame summaries idempotently.
func (m *Manager) Import(ctx context.Context, name, language string, frameRate, frameCount int, source string, frames []model.ImportFrameReq) (*model.Sample, []*model.Frame, error) {
	sm, err := m.st.CreateSample(ctx, name, language, frameRate, frameCount, source)
	if err != nil {
		return nil, nil, err
	}
	imported := make([]*model.Frame, 0, len(frames))
	for _, f := range frames {
		if f.Hash == "" {
			f.Hash = FrameHash(name, f.Index, f.Timestamp)
		}
		fr, err := m.st.ImportFrame(ctx, sm.ID, f.Index, f.Timestamp, f.Hash, f.HasHands, f.Note)
		if err != nil {
			return nil, nil, err
		}
		imported = append(imported, fr)
	}
	// Promote to annotating once frames cover the declared count.
	if len(imported) >= frameCount {
		if err := m.st.UpdateSampleStatus(ctx, sm.ID, model.SampleAnnotating); err != nil {
			return nil, nil, err
		}
		sm.Status = model.SampleAnnotating
	}
	return sm, imported, nil
}

// FrameHash derives a deterministic content hash for a frame summary.
func FrameHash(sampleName string, index int, ts float64) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%.4f", sampleName, index, ts)))
	return fmt.Sprintf("%x", h[:8])
}

// SuggestCandidateSpans proposes contiguous runs of hand-visible frames as
// candidate gesture spans. A gap larger than maxGap splits a run.
func (m *Manager) SuggestCandidateSpans(ctx context.Context, sampleID model.ID, maxGap int) ([][2]int, error) {
	frames, err := m.st.ListFrames(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	var runs [][2]int
	start := -1
	prev := -1
	for _, fr := range frames {
		if !fr.HasHands {
			if start >= 0 {
				runs = append(runs, [2]int{start, prev})
				start = -1
			}
			prev = fr.Index
			continue
		}
		if start < 0 {
			start = fr.Index
		} else if fr.Index-prev > maxGap+1 {
			runs = append(runs, [2]int{start, prev})
			start = fr.Index
		}
		prev = fr.Index
	}
	if start >= 0 {
		runs = append(runs, [2]int{start, prev})
	}
	return runs, nil
}
