package service

import (
	"context"
	"sync"
	"testing"
	"task230-wasmcap/internal/policy"
)

func TestConcurrentPolicyCreationAllocatesEveryVersion(t *testing.T) {
	s := testService(t)
	m, err := s.CreateModule(context.Background(), "policies", `{"functions":[{"name":"main","entry":true}]}`)
	if err != nil { t.Fatal(err) }
	const workers = 20
	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; _, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Allow: []string{"clock.read"}}); errCh <- err }()
	}
	close(start); wg.Wait(); close(errCh)
	for err := range errCh { if err != nil { t.Fatal(err) } }
	items, err := s.Policies(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if len(items) != workers { t.Fatalf("policies=%d", len(items)) }
	for i, item := range items { want := workers - i; if item.Version != want { t.Fatalf("versions: %#v", items) } }
}
