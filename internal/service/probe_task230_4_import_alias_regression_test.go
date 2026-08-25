package service

import (
	"context"
	"testing"
	"task230-wasmcap/internal/policy"
)

func TestQualifiedImportsKeepDistinctCapabilities(t *testing.T) {
	s := testService(t)
	src := `{"imports":[{"namespace":"host","name":"log","capability":"io.write"},{"namespace":"audit","name":"log","capability":"audit.write"}],"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"host.log","kind":"direct","site":"0"},{"from":"main","to":"audit.log","kind":"direct","site":"1"}]}`
	m, err := s.CreateModule(context.Background(), "aliases", src)
	if err != nil { t.Fatal(err) }
	if err = s.ParseModule(context.Background(), m.ID); err != nil { t.Fatal(err) }
	p, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Deny: []string{"io.write", "audit.write"}})
	if err != nil { t.Fatal(err) }
	if err = s.ActivatePolicy(context.Background(), p.ID); err != nil { t.Fatal(err) }
	if _, err = s.Analyze(context.Background(), m.ID); err != nil { t.Fatal(err) }
	findings, err := s.Findings(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if len(findings) != 2 { t.Fatalf("qualified imports collapsed: %#v", findings) }
}
