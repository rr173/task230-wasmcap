package service

import (
	"context"
	"testing"
	"task230-wasmcap/internal/policy"
)

func TestIndirectTargetSurvivesParseAndAnalysis(t *testing.T) {
	s := testService(t)
	src := `{"imports":[{"namespace":"host","name":"log","kind":"func","capability":"io.write"}],"functions":[{"name":"main","entry":true},{"name":"dispatch"}],"edges":[{"from":"main","to":"table","kind":"indirect","site":"main:0","targets":["dispatch"]},{"from":"dispatch","to":"host.log","kind":"direct","site":"dispatch:0"}]}`
	m, err := s.CreateModule(context.Background(), "indirect", src)
	if err != nil { t.Fatal(err) }
	if err = s.ParseModule(context.Background(), m.ID); err != nil { t.Fatal(err) }
	p, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Deny: []string{"io.write"}})
	if err != nil { t.Fatal(err) }
	if err = s.ActivatePolicy(context.Background(), p.ID); err != nil { t.Fatal(err) }
	a, err := s.Analyze(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if a.Status != "complete" || len(a.CapabilityJSON) == 0 || a.CapabilityJSON == "[]" { t.Fatalf("indirect capability disappeared: %#v", a) }
	findings, err := s.Findings(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if len(findings) != 1 || findings[0].Capability != "io.write" { t.Fatalf("findings: %#v", findings) }
}
