package service

import (
	"context"
	"testing"
	"task230-wasmcap/internal/policy"
)

func TestCancelledProofRequestDoesNotPublishEvidence(t *testing.T) {
	s := testService(t)
	m, err := s.CreateModule(context.Background(), "cancelled", `{"functions":[{"name":"main","entry":true}]}`)
	if err != nil { t.Fatal(err) }
	if err = s.ParseModule(context.Background(), m.ID); err != nil { t.Fatal(err) }
	p, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Allow: []string{"clock.read"}})
	if err != nil { t.Fatal(err) }
	if err = s.ActivatePolicy(context.Background(), p.ID); err != nil { t.Fatal(err) }
	if _, err = s.Analyze(context.Background(), m.ID); err != nil { t.Fatal(err) }
	ctx, cancel := context.WithCancel(context.Background()); cancel()
	if _, err = s.CreateProof(ctx, m.ID); err == nil { t.Fatal("cancelled proof unexpectedly succeeded") }
	proofs, err := s.Proofs(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if len(proofs) != 0 { t.Fatalf("cancelled request published proofs: %#v", proofs) }
}
