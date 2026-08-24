package graph

import (
	"task230-wasmcap/internal/parser"
	"testing"
)

func TestIndirectTargetsReachImport(t *testing.T) {
	spec := parser.ModuleSpec{
		Imports:   []parser.ImportSpec{{Namespace: "host", Name: "log", Capability: "io.write"}},
		Functions: []parser.FunctionSpec{{Name: "main", Entry: true}, {Name: "helper"}},
		Edges:     []parser.EdgeSpec{{From: "main", To: "table", Kind: "indirect", Targets: []string{"helper"}}, {From: "helper", To: "host.log"}},
	}
	paths := Build(spec).CapabilityPaths()
	if len(paths) != 1 || paths[0].Capability != "io.write" {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}

func TestUnreachableImportIsNotInClosure(t *testing.T) {
	spec := parser.ModuleSpec{
		Imports:   []parser.ImportSpec{{Namespace: "host", Name: "secret", Capability: "secret.read"}},
		Functions: []parser.FunctionSpec{{Name: "main", Entry: true}},
	}
	if got := len(Build(spec).CapabilityPaths()); got != 0 {
		t.Fatalf("got %d paths", got)
	}
}
