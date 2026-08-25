package service

import (
	"context"
	"encoding/json"
	"task230-wasmcap/internal/policy"
	"task230-wasmcap/internal/store"
	"testing"
)

func testService(t *testing.T) *Service {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st)
}

// When two namespaces expose the same-named import with the SAME capability,
// each reachable import must produce its own finding. The earlier finding-ID
// keyed only on capability+kind, so the second insert collided and dropped one
// (or aborted the analysis), leaving the capability boundary incomplete.
func TestSameNamedImportsAcrossNamespacesProduceDistinctFindings(t *testing.T) {
	s := testService(t)
	src := `{"imports":[{"namespace":"host","name":"log","kind":"func","capability":"io.write"},{"namespace":"wasi","name":"log","kind":"func","capability":"io.write"}],"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"host.log","kind":"direct","site":"0"},{"from":"main","to":"wasi.log","kind":"direct","site":"1"}]}`
	m, err := s.CreateModule(context.Background(), "twins", src)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ParseModule(context.Background(), m.ID); err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Deny: []string{"io.write"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ActivatePolicy(context.Background(), p.ID); err != nil {
		t.Fatal(err)
	}
	a, err := s.Analyze(context.Background(), m.ID)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if a.Status != "complete" {
		t.Fatalf("status %s", a.Status)
	}
	fs, _ := s.Findings(context.Background(), m.ID)
	if len(fs) != 2 {
		t.Fatalf("expected one finding per namespace import, got %d: %#v", len(fs), fs)
	}
	seen := map[string]bool{}
	for _, f := range fs {
		var p []string
		_ = json.Unmarshal([]byte(f.PathJSON), &p)
		if len(p) > 0 {
			seen[p[len(p)-1]] = true
		}
	}
	if !seen["host.log"] || !seen["wasi.log"] {
		t.Fatalf("expected findings for both host.log and wasi.log, got %v", seen)
	}
}

func TestAnalyzeFindsDeniedReachableImport(t *testing.T) {
	s := testService(t)
	src := `{"imports":[{"namespace":"host","name":"log","kind":"func","capability":"io.write"}],"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"host.log","kind":"direct","site":"0"}]}`
	m, err := s.CreateModule(context.Background(), "demo", src)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ParseModule(context.Background(), m.ID); err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Deny: []string{"io.write"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ActivatePolicy(context.Background(), p.ID); err != nil {
		t.Fatal(err)
	}
	a, err := s.Analyze(context.Background(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != "complete" {
		t.Fatalf("status %s", a.Status)
	}
	fs, _ := s.Findings(context.Background(), m.ID)
	if len(fs) != 1 {
		t.Fatalf("findings %#v", fs)
	}
}

func TestPolicyChangeProducesVerifiedAnalysis(t *testing.T) {
	s := testService(t)
	src := `{"imports":[{"namespace":"host","name":"clock","kind":"func","capability":"clock.read"}],"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"host.clock"}]}`
	m, _ := s.CreateModule(context.Background(), "clock", src)
	_ = s.ParseModule(context.Background(), m.ID)
	p, _ := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Deny: []string{"clock.read"}})
	_ = s.ActivatePolicy(context.Background(), p.ID)
	_, _ = s.Analyze(context.Background(), m.ID)
	p2, _ := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Allow: []string{"clock.read"}})
	_ = s.ActivatePolicy(context.Background(), p2.ID)
	a, err := s.Analyze(context.Background(), m.ID)
	if err != nil || a.Status != "complete" {
		t.Fatalf("analysis: %v %#v", err, a)
	}
}
