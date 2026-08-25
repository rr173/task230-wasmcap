package analysis

import (
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/policy"
	"testing"
)

func TestSummaryRaisesRiskForDeniedPath(t *testing.T) {
	paths := []graph.Path{{Capability: "io.write", Nodes: []string{"main", "helper", "host.log"}}}
	r := Summarize(map[string][]string{"main": {}, "helper": {}, "host.log": {}}, paths, []policy.Violation{{Capability: "io.write"}})
	if r.RiskScore == 0 || r.MaxPathDepth != 3 {
		t.Fatalf("unexpected report %#v", r)
	}
}
