package analysis

import (
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/policy"
	"testing"
)

func TestImpactGroupsCapabilitiesByNamespace(t *testing.T) {
	i := BuildImpact([]graph.Path{{Capability: "io.read"}, {Capability: "io.write"}, {Capability: "clock.read"}}, []policy.Violation{{Capability: "io.write"}})
	if i.NamespaceCount() != 2 || !i.HasDenied() || i.ExposureScore() == 0 {
		t.Fatalf("unexpected impact %#v", i)
	}
}
