package demo

import (
	"context"
	"fmt"
	"os"
	"task230-wasmcap/internal/parser"
	"task230-wasmcap/internal/policy"
	"task230-wasmcap/internal/service"
	"task230-wasmcap/internal/store"
)

type Result struct {
	ModuleID  string `json:"module_id"`
	Imports   int    `json:"imports"`
	Functions int    `json:"functions"`
	Edges     int    `json:"edges"`
	Findings  int    `json:"findings"`
	ProofHash string `json:"proof_hash"`
	Persisted bool   `json:"persisted"`
}

func Run(ctx context.Context) (*Result, error) {
	f, err := os.CreateTemp("", "wasmcap_smoke_*.db")
	if err != nil {
		return nil, err
	}
	path := f.Name()
	_ = f.Close()
	defer os.Remove(path)
	st, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	svc := service.New(st)
	m, err := svc.CreateModule(ctx, "demo-module", parser.ExampleSource())
	if err != nil {
		return nil, err
	}
	if err = svc.ParseModule(ctx, m.ID); err != nil {
		return nil, err
	}
	p, err := svc.CreatePolicy(ctx, m.ID, policy.Rules{Allow: []string{"clock.read"}, Deny: []string{"io.write"}, RejectUnknown: true})
	if err != nil {
		return nil, err
	}
	if err = svc.ActivatePolicy(ctx, p.ID); err != nil {
		return nil, err
	}
	a, err := svc.Analyze(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	findings, err := svc.Findings(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	pr, err := svc.CreateProof(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	imports, _ := svc.Imports(ctx, m.ID)
	functions, _ := svc.Functions(ctx, m.ID)
	edges, _ := svc.Edges(ctx, m.ID)
	if err = st.Close(); err != nil {
		return nil, err
	}
	reopened, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	defer reopened.Close()
	svc2 := service.New(reopened)
	got, err := svc2.Module(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	proofs, err := svc2.Proofs(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	proofPresent, err := reopened.ProofExists(ctx, string(m.ID), pr.RootHash)
	if err != nil {
		return nil, err
	}
	moduleCount, err := reopened.ModuleTableCount(ctx, "modules")
	if err != nil {
		return nil, err
	}
	persisted := got.ID == m.ID && len(proofs) == 1 && proofs[0].RootHash == pr.RootHash && proofPresent && moduleCount == 1 && a.ID != ""
	if !persisted {
		return nil, fmt.Errorf("persistence check failed")
	}
	return &Result{ModuleID: string(m.ID), Imports: len(imports), Functions: len(functions), Edges: len(edges), Findings: len(findings), ProofHash: pr.RootHash, Persisted: persisted}, nil
}
