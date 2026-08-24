package demo

import (
	"context"
	"fmt"
	"os"

	"task230-signlang/internal/model"
	"task230-signlang/internal/service"
	"task230-signlang/internal/store"
)

// Result summarizes what the embedded self-check exercised.
type Result struct {
	SampleID       model.ID `json:"sample_id"`
	Frames         int      `json:"frames"`
	Segments       int      `json:"segments"`
	Opinions       int      `json:"opinions"`
	Adjudications  int      `json:"adjudications"`
	CorpusVersions int      `json:"corpus_versions"`
	Persisted      bool     `json:"persisted"`
}

// Seed runs the end-to-end self-check against a file-backed database: it
// imports a sample, proposes gesture segments from two annotators that diverge,
// adjudicates the conflict, freezes a corpus version, then closes and reopens
// the database to prove persistence and restart recovery. It returns the result
// and an error if any step fails.
func Seed(ctx context.Context) (*Result, error) {
	// A temp file database makes restart recovery a real exercise rather than
	// an in-memory no-op.
	f, err := os.CreateTemp("", "signlang_smoke_*.db")
	if err != nil {
		return nil, fmt.Errorf("temp file: %w", err)
	}
	dbPath := f.Name()
	_ = f.Close()
	defer os.Remove(dbPath)

	st, err := store.Open(dbPath)
	if err != nil {
		return nil, err
	}

	svc := service.New(st)

	// 1. Import a sample with 120 frames (every 3rd frame has hands visible).
	reqFrames := make([]model.ImportFrameReq, 0, 120)
	for i := 0; i < 120; i++ {
		reqFrames = append(reqFrames, model.ImportFrameReq{
			Index: i, Timestamp: float64(i) / 25.0, Hash: "", HasHands: i%3 == 0, Note: "",
		})
	}
	sm, frames, err := svc.ImportSample(ctx, "demo_clip", "CSL", 25, 120, "self-check", reqFrames)
	if err != nil {
		return nil, fmt.Errorf("import sample: %w", err)
	}
	if _, err := svc.AddSpeaker(ctx, sm.ID, "A", "signer"); err != nil {
		return nil, err
	}

	// 2. Annotator A proposes a segment 10..40 "你好".
	segA, err := svc.ProposeSegment(ctx, sm.ID, "annotator_A", 10, 40, "你好", false)
	if err != nil {
		return nil, fmt.Errorf("propose A: %w", err)
	}
	// Annotator B proposes the same span but with a different end frame -> divergence.
	if _, err := svc.ProposeSegment(ctx, sm.ID, "annotator_B", 10, 46, "你好", false); err != nil {
		return nil, fmt.Errorf("propose B: %w", err)
	}

	// 3. Both submit opinions on segment A; they disagree on the end frame.
	if _, err := svc.SubmitOpinion(ctx, segA.ID, "annotator_A", 10, 40, "你好", "ending at 40"); err != nil {
		return nil, fmt.Errorf("opinion A: %w", err)
	}
	if _, err := svc.SubmitOpinion(ctx, segA.ID, "annotator_B", 10, 46, "你好", "ending at 46"); err != nil {
		return nil, fmt.Errorf("opinion B: %w", err)
	}

	// 4. Adjudicator chooses A's boundary.
	if _, err := svc.Adjudicate(ctx, segA.ID, "op_auto", "chief", 10, 40, "你好", "follows A"); err != nil {
		return nil, fmt.Errorf("adjudicate: %w", err)
	}

	// 5. Freeze a corpus version.
	cv, err := svc.FreezeCorpus(ctx, sm.ID, "")
	if err != nil {
		return nil, fmt.Errorf("freeze: %w", err)
	}

	// 6. Restart recovery: close and reopen the same file DB, re-read entities.
	if err := st.Close(); err != nil {
		return nil, err
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("reopen: %w", err)
	}
	defer reopened.Close()
	svc2 := service.New(reopened)
	if err := svc2.Recover(ctx); err != nil {
		return nil, err
	}
	got, err := svc2.GetSample(ctx, sm.ID)
	if err != nil {
		return nil, fmt.Errorf("recover sample: %w", err)
	}
	segs, err := svc2.ListSegments(ctx, sm.ID)
	if err != nil {
		return nil, err
	}
	vers, err := svc2.ListCorpusVersions(ctx, sm.ID)
	if err != nil {
		return nil, err
	}

	persisted := got.Status == model.SamplePublished && len(segs) == 2 && len(vers) >= 1 && vers[0].ID == cv.ID
	return &Result{
		SampleID:       sm.ID,
		Frames:         len(frames),
		Segments:       len(segs),
		Opinions:       2,
		Adjudications:  1,
		CorpusVersions: len(vers),
		Persisted:      persisted,
	}, nil
}
