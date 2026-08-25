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

// Two namespaces that happen to expose the same function name ("log") must
// remain distinct import nodes, each retaining its own capability. Earlier the
// import node was aliased onto the bare name, collapsing both imports and
// losing one capability from the closure.
func TestSameNamedImportsAcrossNamespacesKeptSeparate(t *testing.T) {
	spec := parser.ModuleSpec{
		Imports: []parser.ImportSpec{
			{Namespace: "host", Name: "log", Capability: "io.write"},
			{Namespace: "wasi", Name: "log", Capability: "wasi.log"},
		},
		Functions: []parser.FunctionSpec{{Name: "main", Entry: true}},
		Edges: []parser.EdgeSpec{
			{From: "main", To: "host.log", Kind: "direct", Site: "0"},
			{From: "main", To: "wasi.log", Kind: "direct", Site: "1"},
		},
	}
	paths := Build(spec).CapabilityPaths()
	if len(paths) != 2 {
		t.Fatalf("expected one retained path per namespace, got %d: %#v", len(paths), paths)
	}
	caps := map[string]bool{}
	for _, p := range paths {
		caps[p.Capability] = true
	}
	if !caps["io.write"] || !caps["wasi.log"] {
		t.Fatalf("both capabilities must be retained, got %v", caps)
	}
}
