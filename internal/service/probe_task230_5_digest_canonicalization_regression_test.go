package service

import (
	"context"
	"testing"
)

func TestSemanticallyEquivalentDescriptorsShareDigest(t *testing.T) {
	s := testService(t)
	first := `{"capabilities":["io.write","clock.read"],"imports":[{"namespace":"host","name":"log","capability":"io.write"}],"functions":[{"name":"main","entry":true}]}`
	second := `{"capabilities":["clock.read","io.write"],"imports":[{"namespace":"host","name":"log","capability":"io.write"}],"functions":[{"name":"main","entry":true}]}`
	if _, err := s.CreateModule(context.Background(), "first", first); err != nil { t.Fatal(err) }
	if _, err := s.CreateModule(context.Background(), "second", second); err == nil { t.Fatal("expected duplicate semantic module") }
}
