package proof

import (
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/policy"
	"testing"
)

func TestProofHashIsSelfVerifying(t *testing.T) {
	doc, hash, err := Build("abc", 2, []string{"helper", "main"}, []graph.Path{{Capability: "io.write", Nodes: []string{"main", "host.log"}}}, []policy.Violation{{Capability: "io.write", Kind: "denied_capability"}})
	if err != nil || !Verify(doc, hash) {
		t.Fatalf("proof invalid: %v %s", err, hash)
	}
	if Verify(doc+"x", hash) {
		t.Fatal("mutated proof verified")
	}
}
