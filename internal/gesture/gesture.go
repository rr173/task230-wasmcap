package gesture

import (
	"context"
	"sort"

	"task230-signlang/internal/model"
	"task230-signlang/internal/store"
)

// Manager implements gesture-segment boundary rules and overlap detection.
type Manager struct {
	st *store.Store
}

// New builds a gesture Manager.
func New(st *store.Store) *Manager { return &Manager{st: st} }

// Propose validates a proposed segment, persists it and refreshes overlap
// flags against all other segments of the same sample.
func (m *Manager) Propose(ctx context.Context, sampleID, authorID model.ID, startFrame, endFrame int, semantic string, nonHand bool) (*model.GestureSegment, error) {
	if startFrame < 0 || endFrame < startFrame {
		return nil, model.ErrInvalidArgument
	}
	sm, err := m.st.GetSample(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	if sm.Status != model.SampleAnnotating && sm.Status != model.SampleAdjudicating {
		return nil, model.ErrBadTransition
	}
	if authorID == "" {
		return nil, model.ErrUnknownSpeaker
	}
	gs, err := m.st.CreateSegment(ctx, sampleID, authorID, startFrame, endFrame, semantic, nonHand)
	if err != nil {
		return nil, err
	}
	if err := m.refreshOverlaps(ctx, sampleID); err != nil {
		return nil, err
	}
	return m.st.GetSegment(ctx, gs.ID)
}

// refreshOverlaps marks every pair of intersecting segments as overlapping.
func (m *Manager) refreshOverlaps(ctx context.Context, sampleID model.ID) error {
	segs, err := m.st.ListSegments(ctx, sampleID)
	if err != nil {
		return err
	}
	for i := range segs {
		overlap := false
		for j := range segs {
			if i == j {
				continue
			}
			if intersects(segs[i], segs[j]) {
				overlap = true
				break
			}
		}
		if err := m.st.MarkSegmentOverlap(ctx, segs[i].ID, overlap); err != nil {
			return err
		}
	}
	return nil
}

// intersects reports whether two segments share at least one frame.
func intersects(a, b *model.GestureSegment) bool {
	return a.StartFrame <= b.EndFrame && b.StartFrame <= a.EndFrame
}

// BoundaryStats summarizes a sample's segment boundaries: min/max covered
// frames, count and how many are overlapping.
func (m *Manager) BoundaryStats(ctx context.Context, sampleID model.ID) (map[string]any, error) {
	segs, err := m.st.ListSegments(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	if len(segs) == 0 {
		return map[string]any{"count": 0, "overlapping": 0}, nil
	}
	minS, maxE := segs[0].StartFrame, segs[0].EndFrame
	overlapping := 0
	for _, s := range segs {
		if s.StartFrame < minS {
			minS = s.StartFrame
		}
		if s.EndFrame > maxE {
			maxE = s.EndFrame
		}
		if s.Overlap {
			overlapping++
		}
	}
	return map[string]any{
		"count":       len(segs),
		"overlapping": overlapping,
		"min_start":   minS,
		"max_end":     maxE,
	}, nil
}

// SortByStart orders segments by their starting frame (stable).
func SortByStart(segs []*model.GestureSegment) {
	sort.SliceStable(segs, func(i, j int) bool {
		if segs[i].StartFrame == segs[j].StartFrame {
			return segs[i].EndFrame < segs[j].EndFrame
		}
		return segs[i].StartFrame < segs[j].StartFrame
	})
}
