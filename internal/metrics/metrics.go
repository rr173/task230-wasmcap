package metrics

import "sync"

// Metrics tracks lifetime operation counts for observability and the
// --smoke-test contract reporting.
type Metrics struct {
	mu             sync.Mutex
	Samples        int `json:"samples"`
	Frames         int `json:"frames"`
	Segments       int `json:"segments"`
	Opinions       int `json:"opinions"`
	Adjudications  int `json:"adjudications"`
	CorpusVersions int `json:"corpus_versions"`
}

// Incr bumps a named counter. Unknown names are ignored.
func (m *Metrics) Incr(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch name {
	case "samples":
		m.Samples++
	case "frames":
		m.Frames++
	case "segments":
		m.Segments++
	case "opinions":
		m.Opinions++
	case "adjudications":
		m.Adjudications++
	case "corpus_versions":
		m.CorpusVersions++
	}
}

// Snapshot returns a shallow copy of the counters.
func (m *Metrics) Snapshot() Metrics {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Metrics{
		Samples:        m.Samples,
		Frames:         m.Frames,
		Segments:       m.Segments,
		Opinions:       m.Opinions,
		Adjudications:  m.Adjudications,
		CorpusVersions: m.CorpusVersions,
	}
}
