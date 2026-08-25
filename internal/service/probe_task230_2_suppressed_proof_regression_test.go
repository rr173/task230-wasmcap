package service

import (
	"context"
	"encoding/json"
	"testing"
	"task230-wasmcap/internal/policy"
)

func TestSuppressedFindingIsExcludedFromPublishedProof(t *testing.T) {
	s := testService(t)
	src := `{"imports":[{"namespace":"host","name":"log","kind":"func","capability":"io.write"}],"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"host.log","kind":"direct","site":"0"}]}`
	m, err := s.CreateModule(context.Background(), "suppressed", src)
	if err != nil { t.Fatal(err) }
	if err = s.ParseModule(context.Background(), m.ID); err != nil { t.Fatal(err) }
	p, err := s.CreatePolicy(context.Background(), m.ID, policy.Rules{Deny: []string{"io.write"}})
	if err != nil { t.Fatal(err) }
	if err = s.ActivatePolicy(context.Background(), p.ID); err != nil { t.Fatal(err) }
	if _, err = s.Analyze(context.Background(), m.ID); err != nil { t.Fatal(err) }
	findings, err := s.Findings(context.Background(), m.ID)
	if err != nil || len(findings) != 1 { t.Fatalf("findings: %v %#v", err, findings) }
	if err = s.ResolveFinding(context.Background(), findings[0].ID, "suppressed"); err != nil { t.Fatal(err) }
	proof, err := s.CreateProof(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	var doc struct{ Violations []policy.Violation `json:"violations"` }
	if err = json.Unmarshal([]byte(proof.Document), &doc); err != nil { t.Fatal(err) }
	if len(doc.Violations) != 0 { t.Fatalf("suppressed violation published: %#v", doc.Violations) }
}
