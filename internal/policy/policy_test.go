package policy

import (
	"task230-wasmcap/internal/graph"
	"testing"
)

func TestDenyWinsOverAllow(t *testing.T) {
	paths := []graph.Path{{Capability: "io.write", Nodes: []string{"main", "host.log"}}}
	violations := Evaluate(paths, Rules{Allow: []string{"io.write"}, Deny: []string{"io.write"}})
	if len(violations) != 1 || violations[0].Kind != "denied_capability" {
		t.Fatalf("unexpected: %#v", violations)
	}
}

func TestUnknownCanBeAllowedWhenPolicyIsOpen(t *testing.T) {
	paths := []graph.Path{{Capability: "clock.read", Nodes: []string{"main", "host.clock"}}}
	if got := Evaluate(paths, Rules{RejectUnknown: false}); len(got) != 0 {
		t.Fatalf("unexpected violations: %#v", got)
	}
}
