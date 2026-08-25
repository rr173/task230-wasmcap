package service

import (
	"context"
	"task230-wasmcap/internal/model"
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

// proofableModule stands up a module that is ready to publish a proof.
func proofableModule(t *testing.T, s *Service) model.ID {
	t.Helper()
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
	if _, err = s.Analyze(context.Background(), m.ID); err != nil {
		t.Fatal(err)
	}
	return m.ID
}

func TestCancelledProofPublishLeavesNoProof(t *testing.T) {
	s := testService(t)
	moduleID := proofableModule(t, s)

	// A proof publish request whose context is already cancelled must not
	// persist a new proof.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.CreateProof(ctx, moduleID); err == nil {
		t.Fatal("expected error from cancelled proof publish, got nil")
	}
	proofs, err := s.Proofs(context.Background(), moduleID)
	if err != nil {
		t.Fatal(err)
	}
	if len(proofs) != 0 {
		t.Fatalf("cancelled publish persisted %d proof(s)", len(proofs))
	}

	// A non-cancelled request still publishes exactly one proof.
	if _, err = s.CreateProof(context.Background(), moduleID); err != nil {
		t.Fatal(err)
	}
	proofs, err = s.Proofs(context.Background(), moduleID)
	if err != nil {
		t.Fatal(err)
	}
	if len(proofs) != 1 {
		t.Fatalf("expected 1 proof after publish, got %d", len(proofs))
	}
}
