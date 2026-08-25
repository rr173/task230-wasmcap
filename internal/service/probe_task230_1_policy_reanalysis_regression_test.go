package service

import (
	"context"
	"encoding/json"
	"testing"
	"task230-wasmcap/internal/policy"
)

func TestPolicyReanalysisReplacesPriorEvidence(t *testing.T) {
	s := testService(t)
	src := `{"imports":[{"namespace":"host","name":"log","kind":"func","capability":"io.write"}],"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"host.log","kind":"direct","site":"0"}]}`
	m, err := s.CreateModule(context.Background(), "reanalysis", src)
	if err != nil { t.Fatal(err) }
	if err = s.ParseModule(context.Background(), m.ID); err != nil { t.Fatal(err) }
	p1, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Deny: []string{"io.write"}})
	if err != nil { t.Fatal(err) }
	if err = s.ActivatePolicy(context.Background(), p1.ID); err != nil { t.Fatal(err) }
	if _, err = s.Analyze(context.Background(), m.ID); err != nil { t.Fatal(err) }
	p2, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Allow: []string{"io.write"}})
	if err != nil { t.Fatal(err) }
	if err = s.ActivatePolicy(context.Background(), p2.ID); err != nil { t.Fatal(err) }
	if _, err = s.Analyze(context.Background(), m.ID); err != nil { t.Fatal(err) }
	findings, err := s.Findings(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if len(findings) != 0 { t.Fatalf("old analysis evidence leaked: %#v", findings) }
	proof, err := s.CreateProof(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	var doc struct{ Violations []policy.Violation `json:"violations"` }
	if err = json.Unmarshal([]byte(proof.Document), &doc); err != nil { t.Fatal(err) }
	if len(doc.Violations) != 0 { t.Fatalf("proof contains stale violations: %#v", doc.Violations) }
}
