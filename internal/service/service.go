package service

import (
	"context"

	"task230-signlang/internal/conflict"
	"task230-signlang/internal/corpus"
	"task230-signlang/internal/gesture"
	"task230-signlang/internal/metrics"
	"task230-signlang/internal/model"
	"task230-signlang/internal/sample"
	"task230-signlang/internal/store"
)

// Service is the orchestration layer that wires domain managers together and
// enforces cross-entity invariants (state machine gating, authorship checks).
type Service struct {
	st      *store.Store
	sample  *sample.Manager
	gesture *gesture.Manager
	conflict *conflict.Manager
	corpus  *corpus.Manager
	metrics *metrics.Metrics
}

// New builds a Service from a store.
func New(st *store.Store) *Service {
	return &Service{
		st:       st,
		sample:   sample.New(st),
		gesture:  gesture.New(st),
		conflict: conflict.New(st),
		corpus:   corpus.New(st),
		metrics:  &metrics.Metrics{},
	}
}

// Metrics returns the shared metrics collector.
func (s *Service) Metrics() *metrics.Metrics { return s.metrics }

// Recover delegates restart recovery to the store.
func (s *Service) Recover(ctx context.Context) error { return s.st.Recover(ctx) }

// Sample domain accessors.
func (s *Service) ImportSample(ctx context.Context, name, language string, fr, fc int, source string, frames []model.ImportFrameReq) (*model.Sample, []*model.Frame, error) {
	sm, fr2, err := s.sample.Import(ctx, name, language, fr, fc, source, frames)
	if err == nil {
		s.metrics.Incr("samples")
		s.metrics.Incr("frames")
	}
	return sm, fr2, err
}

func (s *Service) AddSpeaker(ctx context.Context, sampleID model.ID, label, role string) (*model.Speaker, error) {
	return s.st.AddSpeaker(ctx, sampleID, label, role)
}

func (s *Service) ListSamples(ctx context.Context) ([]*model.Sample, error) {
	return s.st.ListSamples(ctx)
}

func (s *Service) GetSample(ctx context.Context, id model.ID) (*model.Sample, error) {
	return s.st.GetSample(ctx, id)
}

func (s *Service) ListFrames(ctx context.Context, sampleID model.ID) ([]*model.Frame, error) {
	return s.st.ListFrames(ctx, sampleID)
}

func (s *Service) SuggestSpans(ctx context.Context, sampleID model.ID, maxGap int) ([][2]int, error) {
	return s.sample.SuggestCandidateSpans(ctx, sampleID, maxGap)
}

// Gesture domain.
func (s *Service) ProposeSegment(ctx context.Context, sampleID, authorID model.ID, sf, ef int, semantic string, nonHand bool) (*model.GestureSegment, error) {
	gs, err := s.gesture.Propose(ctx, sampleID, authorID, sf, ef, semantic, nonHand)
	if err == nil {
		s.metrics.Incr("segments")
	}
	return gs, err
}

func (s *Service) ListSegments(ctx context.Context, sampleID model.ID) ([]*model.GestureSegment, error) {
	return s.st.ListSegments(ctx, sampleID)
}

func (s *Service) BoundaryStats(ctx context.Context, sampleID model.ID) (map[string]any, error) {
	return s.gesture.BoundaryStats(ctx, sampleID)
}

// Conflict domain.
func (s *Service) SubmitOpinion(ctx context.Context, segmentID, authorID model.ID, sf, ef int, semantic, rationale string) ([]*model.Opinion, error) {
	ops, err := s.conflict.SubmitOpinion(ctx, segmentID, authorID, sf, ef, semantic, rationale)
	if err == nil {
		s.metrics.Incr("opinions")
	}
	return ops, err
}

func (s *Service) Adjudicate(ctx context.Context, segmentID, chosenOpID model.ID, adjudicator string, sf, ef int, semantic, rationale string) (*model.Adjudication, error) {
	adj, err := s.conflict.Adjudicate(ctx, segmentID, chosenOpID, adjudicator, sf, ef, semantic, rationale)
	if err == nil {
		s.metrics.Incr("adjudications")
	}
	return adj, err
}

func (s *Service) DivergenceCount(ctx context.Context, sampleID model.ID) (int, error) {
	return s.conflict.DivergenceCount(ctx, sampleID)
}

// Corpus domain.
func (s *Service) FreezeCorpus(ctx context.Context, sampleID model.ID, snapshot string) (*model.CorpusVersion, error) {
	cv, err := s.corpus.Freeze(ctx, sampleID, snapshot)
	if err == nil {
		s.metrics.Incr("corpus_versions")
	}
	return cv, err
}

func (s *Service) ListCorpusVersions(ctx context.Context, sampleID model.ID) ([]*model.CorpusVersion, error) {
	return s.st.ListCorpusVersions(ctx, sampleID)
}
