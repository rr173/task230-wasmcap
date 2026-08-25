package service

import (
	"context"
	"sync"
	"testing"
)

func TestConcurrentDuplicateModuleCreationReturnsDomainConflict(t *testing.T) {
	s := testService(t)
	src := `{"functions":[{"name":"main","entry":true}]}`
	const workers = 20
	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; _, err := s.CreateModule(context.Background(), "same", src); errCh <- err }()
	}
	close(start); wg.Wait(); close(errCh)
	successes, duplicates := 0, 0
	for err := range errCh {
		if err == nil { successes++ } else if err.Error() == "duplicate resource" { duplicates++ } else { t.Errorf("unexpected concurrent result: %v", err) }
	}
	if successes != 1 || duplicates != workers-1 { t.Fatalf("successes=%d duplicates=%d", successes, duplicates) }
}
