package service

import (
	"context"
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
