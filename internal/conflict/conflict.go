package conflict

import (
	"context"

	"task230-signlang/internal/model"
	"task230-signlang/internal/store"
)

// Manager handles multi-annotator divergence and adjudication.
type Manager struct {
	st *store.Store
}

// New builds a conflict Manager.
func New(st *store.Store) *Manager { return &Manager{st: st} }

// SubmitOpinion records an annotator's stance and, when it diverges from an
// existing opinion on the same segment, flags both as conflict. It returns the
// full refreshed opinion list for the segment.
func (m *Manager) SubmitOpinion(ctx context.Context, segmentID, authorID model.ID, startFrame, endFrame int, semantic, rationale string) ([]*model.Opinion, error) {
	op, err := m.st.CreateOpinion(ctx, segmentID, authorID, startFrame, endFrame, semantic, rationale)
	if err != nil {
		return nil, err
	}
	_ = op
	others, err := m.st.ListOpinions(ctx, segmentID)
	if err != nil {
		return nil, err
	}
	diverges := false
	for _, o := range others {
		if o.ID == op.ID {
			continue
		}
		if o.EndFrame != op.EndFrame || o.StartFrame != op.StartFrame || o.Semantic != op.Semantic {
			diverges = true
			if o.Status != model.OpinionConflict {
				if err := m.st.SetOpinionStatus(ctx, o.ID, model.OpinionConflict); err != nil {
					return nil, err
				}
			}
		}
	}
	if diverges {
		if err := m.st.SetOpinionStatus(ctx, op.ID, model.OpinionConflict); err != nil {
			return nil, err
		}
		// Promote the owning sample to adjudicating.
		seg, err := m.st.GetSegment(ctx, segmentID)
		if err != nil {
			return nil, err
		}
		if err := m.st.UpdateSampleStatus(ctx, seg.SampleID, model.SampleAdjudicating); err != nil {
			return nil, err
		}
	}
	return m.st.ListOpinions(ctx, segmentID) // reload statuses
}

// Adjudicate resolves a conflict by choosing one opinion and freezing the
// winning boundary onto the segment.
func (m *Manager) Adjudicate(ctx context.Context, segmentID, chosenOpID model.ID, adjudicator string, startFrame, endFrame int, semantic, rationale string) (*model.Adjudication, error) {
	if adjudicator == "" {
		return nil, model.ErrInvalidArgument
	}
	adj, err := m.st.CreateAdjudication(ctx, segmentID, chosenOpID, adjudicator, startFrame, endFrame, semantic, rationale)
	if err != nil {
		return nil, err
	}
	// Mark all opinions on the segment adjudicated, then adopt the winning boundary.
	ops, err := m.st.ListOpinions(ctx, segmentID)
	if err != nil {
		return nil, err
	}
	for _, o := range ops {
		if err := m.st.SetOpinionStatus(ctx, o.ID, model.OpinionAdjudicated); err != nil {
			return nil, err
		}
	}
	// Reflect the winning boundary on the segment and clear overlap flag.
	seg, err := m.st.GetSegment(ctx, segmentID)
	if err != nil {
		return nil, err
	}
	if err := m.st.UpdateSegmentStatus(ctx, segmentID, model.SegAnnotated); err != nil {
		return nil, err
	}
	_ = seg
	return adj, nil
}

// DivergenceCount returns the number of segments in a sample that currently
// carry conflicting opinions.
func (m *Manager) DivergenceCount(ctx context.Context, sampleID model.ID) (int, error) {
	segs, err := m.st.ListSegments(ctx, sampleID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, s := range segs {
		ops, err := m.st.ListOpinions(ctx, s.ID)
		if err != nil {
			return 0, err
		}
		conflict := false
		for _, o := range ops {
			if o.Status == model.OpinionConflict {
				conflict = true
				break
			}
		}
		if conflict {
			count++
		}
	}
	return count, nil
}
