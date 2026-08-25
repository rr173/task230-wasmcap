package analysis

import (
	"task230-wasmcap/internal/graph"
	"testing"
)

func TestValidateClosureFindsBrokenEdge(t *testing.T) {
	g := graph.Graph{Entries: []string{"main"}, Edges: map[string][]string{"main": {"helper"}}, Nodes: map[string]graph.Node{}}
	issues := ValidateClosure(g, []graph.Path{{Capability: "io.write", Nodes: []string{"main", "host.log"}}})
	if len(issues) == 0 {
		t.Fatal("expected guard issue")
	}
}

func TestExplainPathsIsStable(t *testing.T) {
	lines := ExplainPaths([]graph.Path{{Capability: "b", Nodes: []string{"main", "b"}}, {Capability: "a", Nodes: []string{"main", "a"}}})
	if lines[0] == lines[1] {
		t.Fatal("explanations should differ")
	}
}
