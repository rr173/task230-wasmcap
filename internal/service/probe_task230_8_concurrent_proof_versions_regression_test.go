package service

import (
	"context"
	"sync"
	"testing"
	"task230-wasmcap/internal/policy"
)

func TestConcurrentProofPublicationKeepsUniqueVersions(t *testing.T) {
	s := testService(t)
	m, err := s.CreateModule(context.Background(), "proofs", `{"functions":[{"name":"main","entry":true}]}`)
	if err != nil { t.Fatal(err) }
	if err = s.ParseModule(context.Background(), m.ID); err != nil { t.Fatal(err) }
	p, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Allow: []string{"clock.read"}})
	if err != nil { t.Fatal(err) }
	if err = s.ActivatePolicy(context.Background(), p.ID); err != nil { t.Fatal(err) }
	if _, err = s.Analyze(context.Background(), m.ID); err != nil { t.Fatal(err) }
	const workers = 20
	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; _, err := s.CreateProof(context.Background(), m.ID); errCh <- err }()
	}
	close(start); wg.Wait(); close(errCh)
	for err := range errCh { if err != nil { t.Fatal(err) } }
	proofs, err := s.Proofs(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if len(proofs) != workers { t.Fatalf("proofs=%d", len(proofs)) }
	for i, item := range proofs { want := workers - i; if item.Version != want { t.Fatalf("versions: %#v", proofs) } }
}
