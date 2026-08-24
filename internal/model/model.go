package model

import "time"

// Sample is a sign-language video imported into the workbench. It owns an
// ordered list of frames and zero or more speakers present in the clip.
type Sample struct {
	ID          ID        `json:"id"`
	Name        string    `json:"name"`
	Language    string    `json:"language"`    // sign language variety, e.g. "CSL"
	FrameRate   int       `json:"frame_rate"`  // frames per second
	FrameCount  int       `json:"frame_count"` // total decoded frames
	Source      string    `json:"source"`      // origin of the clip
	Status      string    `json:"status"`      // importing|annotating|adjudicating|published|sealed
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SampleStatus values.
const (
	SampleImporting     = "importing"
	SampleAnnotating    = "annotating"
	SampleAdjudicating  = "adjudicating"
	SamplePublished     = "published"
	SampleSealed        = "sealed"
)

// Speaker is a known signer/communicator appearing in a sample.
type Speaker struct {
	ID        ID        `json:"id"`
	SampleID  ID        `json:"sample_id"`
	Label     string    `json:"label"`    // human label, e.g. "A"
	Role      string    `json:"role"`     // signer|interpreter|addressee
	CreatedAt time.Time `json:"created_at"`
}

// Frame is a decoded summary of a single video frame. It is idempotent per
// (sample, index): re-importing the same frame must not duplicate it.
type Frame struct {
	ID        ID        `json:"id"`
	SampleID  ID        `json:"sample_id"`
	Index     int       `json:"index"`      // 0-based frame index
	Timestamp float64   `json:"timestamp"`  // seconds from clip start
	Hash      string    `json:"hash"`       // content hash for idempotency
	HasHands  bool      `json:"has_hands"`  // whether hands are visible
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// GestureSegment is an annotated action boundary: a contiguous span of frames
// carrying one semantic sign unit. Multiple annotators may propose segments on
// the same span which later diverge and require adjudication.
type GestureSegment struct {
	ID         ID        `json:"id"`
	SampleID   ID        `json:"sample_id"`
	AuthorID   ID        `json:"author_id"`  // annotator/speaker proposing it
	StartFrame int       `json:"start_frame"`
	EndFrame   int       `json:"end_frame"`
	Semantic   string    `json:"semantic"`   // gloss / semantic unit label
	NonHand    bool      `json:"non_hand"`   // marks a non-manual marker
	Overlap    bool      `json:"overlap"`    // overlaps another segment
	Status     string    `json:"status"`     // candidate|annotated|overlapping|invalid
	Version    int       `json:"version"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// GestureSegmentStatus values.
const (
	SegCandidate    = "candidate"
	SegAnnotated    = "annotated"
	SegOverlapping  = "overlapping"
	SegInvalid      = "invalid"
)

// Opinion is one annotator's stance on a contested segment (e.g. where the
// ending frame actually is). Conflicting opinions are preserved verbatim.
type Opinion struct {
	ID             ID        `json:"id"`
	SegmentID      ID        `json:"segment_id"`
	AuthorID       ID        `json:"author_id"`
	StartFrame     int       `json:"start_frame"`
	EndFrame       int       `json:"end_frame"`
	Semantic       string    `json:"semantic"`
	Rationale      string    `json:"rationale"`
	Status         string    `json:"status"` // draft|submitted|conflict|adjudicated
	CreatedAt      time.Time `json:"created_at"`
}

// OpinionStatus values.
const (
	OpinionDraft       = "draft"
	OpinionSubmitted   = "submitted"
	OpinionConflict    = "conflict"
	OpinionAdjudicated = "adjudicated"
)

// Adjudication records the binding decision that resolved a conflict between
// opinions on the same segment.
type Adjudication struct {
	ID         ID        `json:"id"`
	SegmentID  ID        `json:"segment_id"`
	ChosenOpID ID        `json:"chosen_opinion_id"`
	Adjudicator string   `json:"adjudicator"`
	StartFrame int       `json:"start_frame"`
	EndFrame   int       `json:"end_frame"`
	Semantic   string    `json:"semantic"`
	Rationale  string    `json:"rationale"`
	CreatedAt  time.Time `json:"created_at"`
}

// CorpusVersion is a frozen, immutable snapshot of the annotated corpus for a
// sample. A newer revision supersedes but never overwrites an older version.
type CorpusVersion struct {
	ID        ID        `json:"id"`
	SampleID  ID        `json:"sample_id"`
	Version   int       `json:"version"`
	Status    string    `json:"status"` // editing|shared|frozen|superseded
	Snapshot  string    `json:"snapshot"` // frozen JSON payload
	CreatedAt time.Time `json:"created_at"`
}

// CorpusVersionStatus values.
const (
	CorpusEditing     = "editing"
	CorpusShared      = "shared"
	CorpusFrozen      = "frozen"
	CorpusSuperseded  = "superseded"
)
