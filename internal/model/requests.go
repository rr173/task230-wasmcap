package model

// Request payloads accepted by the HTTP/API layer. They are validated by the
// service layer; the API layer only does shallow structural decoding.

// CreateSampleReq imports a new video sample.
type CreateSampleReq struct {
	Name       string `json:"name"`
	Language   string `json:"language"`
	FrameRate  int    `json:"frame_rate"`
	FrameCount int    `json:"frame_count"`
	Source     string `json:"source"`
}

// AddSpeakerReq registers a speaker on a sample.
type AddSpeakerReq struct {
	Label string `json:"label"`
	Role  string `json:"role"`
}

// ImportFrameReq adds (idempotently) a single frame summary.
type ImportFrameReq struct {
	Index     int     `json:"index"`
	Timestamp float64 `json:"timestamp"`
	Hash      string  `json:"hash"`
	HasHands  bool    `json:"has_hands"`
	Note      string  `json:"note"`
}

// CreateSegmentReq proposes a gesture segment boundary.
type CreateSegmentReq struct {
	AuthorID   string `json:"author_id"`
	StartFrame int    `json:"start_frame"`
	EndFrame   int    `json:"end_frame"`
	Semantic   string `json:"semantic"`
	NonHand    bool   `json:"non_hand"`
}

// SubmitOpinionReq records an annotator's stance on a segment.
type SubmitOpinionReq struct {
	AuthorID   string `json:"author_id"`
	StartFrame int    `json:"start_frame"`
	EndFrame   int    `json:"end_frame"`
	Semantic   string `json:"semantic"`
	Rationale  string `json:"rationale"`
}

// AdjudicateReq resolves a conflict by choosing one opinion.
type AdjudicateReq struct {
	Adjudicator  string `json:"adjudicator"`
	ChosenOpID   string `json:"chosen_opinion_id"`
	StartFrame   int    `json:"start_frame"`
	EndFrame     int    `json:"end_frame"`
	Semantic     string `json:"semantic"`
	Rationale    string `json:"rationale"`
}

// FreezeCorpusReq publishes a frozen corpus version for a sample.
type FreezeCorpusReq struct {
	Snapshot string `json:"snapshot"`
}
