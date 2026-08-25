package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"task230-wasmcap/internal/analysis"
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/model"
	"task230-wasmcap/internal/parser"
	"task230-wasmcap/internal/policy"
	"task230-wasmcap/internal/proof"
	"task230-wasmcap/internal/store"
)

type Service struct {
	st    *store.Store
	locks sync.Map
}

func New(st *store.Store) *Service { return &Service{st: st} }

func (s *Service) CreateModule(ctx context.Context, name, source string) (*model.Module, error) {
	p, err := parser.Parse(source)
	if err != nil {
		return nil, err
	}
	if _, err = s.st.GetModuleByDigest(ctx, p.Digest); err == nil {
		return nil, model.ErrDuplicate
	}
	return s.st.CreateModule(ctx, name, p.Digest, source)
}
func (s *Service) ParseModule(ctx context.Context, id model.ID) error {
	m, err := s.st.GetModule(ctx, id)
	if err != nil {
		return err
	}
	p, err := parser.Parse(m.Source)
	if err != nil {
		return err
	}
	return s.st.SaveParsed(ctx, id, p)
}
func (s *Service) Module(ctx context.Context, id model.ID) (*model.Module, error) {
	return s.st.GetModule(ctx, id)
}
func (s *Service) Modules(ctx context.Context) ([]*model.Module, error) { return s.st.ListModules(ctx) }
func (s *Service) Imports(ctx context.Context, id model.ID) ([]model.Import, error) {
	return s.st.Imports(ctx, id)
}
func (s *Service) Functions(ctx context.Context, id model.ID) ([]model.Function, error) {
	return s.st.Functions(ctx, id)
}
func (s *Service) Edges(ctx context.Context, id model.ID) ([]model.Edge, error) {
	return s.st.Edges(ctx, id)
}

func (s *Service) CreatePolicy(ctx context.Context, id model.ID, r policy.Rules) (*model.Policy, error) {
	if _, err := s.st.GetModule(ctx, id); err != nil {
		return nil, err
	}
	r = policy.Normalize(r)
	return s.st.CreatePolicy(ctx, id, r.Allow, r.Deny, r.RejectUnknown)
}
func (s *Service) ActivatePolicy(ctx context.Context, id model.ID) error {
	return s.st.ActivatePolicy(ctx, id)
}
func (s *Service) ActivePolicy(ctx context.Context, id model.ID) (*model.Policy, error) {
	return s.st.GetActivePolicy(ctx, id)
}
func (s *Service) Policies(ctx context.Context, id model.ID) ([]model.Policy, error) {
	return s.st.ListPolicies(ctx, id)
}

func (s *Service) Analyze(ctx context.Context, moduleID model.ID) (*model.Analysis, error) {
	mu := s.moduleLock(moduleID)
	mu.Lock()
	defer mu.Unlock()
	m, err := s.st.GetModule(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	if model.IsTerminal(m.Status) {
		return nil, model.ErrSealed
	}
	if !model.CanAnalyze(m.Status) {
		return nil, model.ErrBadTransition
	}
	pol, err := s.st.GetActivePolicy(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	a, err := s.st.CreateAnalysis(ctx, moduleID, pol.Version)
	if err != nil {
		return nil, err
	}
	if err = s.st.MarkAnalysisRunning(ctx, a.ID); err != nil {
		return nil, err
	}
	g, err := s.buildGraph(ctx, moduleID)
	if err != nil {
		_ = s.st.FinishAnalysis(ctx, a.ID, model.AnalysisFailed, "[]", "[]", err.Error())
		return nil, err
	}
	paths := g.CapabilityPaths()
	guardIssues := analysis.ValidateClosure(g, paths)
	violations := policy.Evaluate(paths, policy.Rules{Allow: pol.Allow, Deny: pol.Deny, RejectUnknown: pol.RejectUnknown})
	impact := analysis.BuildImpact(paths, violations)
	policyHistory, _ := s.st.ListPolicies(ctx, moduleID)
	policyChanges := 0
	if len(policyHistory) > 1 {
		policyChanges = analysis.ComparePolicies(policyHistory[1], *pol).ChangeCount()
	}
	reachable := keys(g.Reachable())
	caps := graph.Capabilities(paths)
	report := analysis.Summarize(g.Reachable(), paths, violations)
	rj, _ := json.Marshal(reachable)
	cj, _ := json.Marshal(caps)
	summary := fmt.Sprintf("reachable=%d capabilities=%d violations=%d guard_issues=%d namespaces=%s exposure=%d risk=%d digest=%s policy_changes=%d", len(reachable), len(caps), len(violations), len(guardIssues), impact.NamespaceList(), impact.ExposureScore(), report.RiskScore, report.CapabilityDigest, policyChanges)
	status := model.AnalysisComplete
	if len(violations) > 0 {
		_ = s.st.SetModuleStatus(ctx, moduleID, model.ModuleViolating)
	} else {
		_ = s.st.SetModuleStatus(ctx, moduleID, model.ModuleViolating)
	}
	if err = s.st.FinishAnalysis(ctx, a.ID, status, string(rj), string(cj), summary); err != nil {
		return nil, err
	}
	// Findings belong to the active policy at the moment of analysis. A policy
	// change must not leave the prior run's out-of-bound findings in place, or
	// later listings and proofs would describe the superseded policy instead of
	// the current one. Discard everything the module accumulated so far and let
	// the freshly evaluated violations repopulate it.
	if err = s.st.DeleteFindingsByModule(ctx, moduleID); err != nil {
		return nil, err
	}
	for _, v := range violations {
		path, _ := json.Marshal(v.Path)
		if err = s.st.CreateFinding(ctx, model.Finding{ID: model.ID(s.stableFindingID(a.ID, v.Capability, v.Kind)), ModuleID: moduleID, AnalysisID: a.ID, Capability: v.Capability, Kind: v.Kind, PathJSON: string(path), Status: model.FindingOpen, Explanation: v.Explanation}); err != nil {
			return nil, err
		}
	}
	return s.st.GetAnalysis(ctx, a.ID)
}

func (s *Service) Analysis(ctx context.Context, id model.ID) (*model.Analysis, error) {
	return s.st.GetAnalysis(ctx, id)
}
func (s *Service) LatestAnalysis(ctx context.Context, id model.ID) (*model.Analysis, error) {
	return s.st.LatestAnalysis(ctx, id)
}
func (s *Service) Findings(ctx context.Context, id model.ID) ([]model.Finding, error) {
	return s.st.ListFindings(ctx, id)
}
func (s *Service) ResolveFinding(ctx context.Context, id model.ID, status string) error {
	if status != model.FindingAcknowledged && status != model.FindingSuppressed {
		return model.ErrInvalid
	}
	return s.st.UpdateFindingStatus(ctx, id, status)
}

func (s *Service) CreateProof(ctx context.Context, moduleID model.ID) (*model.Proof, error) {
	m, err := s.st.GetModule(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	if m.Status == model.ModuleSealed {
		return nil, model.ErrSealed
	}
	pol, err := s.st.GetActivePolicy(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	a, err := s.st.LatestAnalysis(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	if a.Status != model.AnalysisComplete {
		return nil, model.ErrBadTransition
	}
	g, err := s.buildGraph(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	paths := g.CapabilityPaths()
	// The proof certifies what the active policy makes reachable; the violations
	// it carries must come from re-evaluating that policy, not from the findings
	// table. Findings can be acknowledged or suppressed by an operator and would
	// otherwise let a stale or acknowledged violation leak into a freshly
	// published proof that is meant to reflect the current policy alone.
	violations := policy.Evaluate(paths, policy.Rules{Allow: pol.Allow, Deny: pol.Deny, RejectUnknown: pol.RejectUnknown})
	doc, hash, err := proof.Build(m.Digest, pol.Version, keys(g.Reachable()), paths, violations)
	if err != nil {
		return nil, err
	}
	return s.st.CreateProof(ctx, moduleID, pol.Version, doc, hash)
}
func (s *Service) Proofs(ctx context.Context, id model.ID) ([]model.Proof, error) {
	return s.st.ListProofs(ctx, id)
}
func (s *Service) Proof(ctx context.Context, id model.ID) (*model.Proof, error) {
	return s.st.GetProof(ctx, id)
}
func (s *Service) Seal(ctx context.Context, id model.ID) error {
	m, err := s.st.GetModule(ctx, id)
	if err != nil {
		return err
	}
	if !model.CanSeal(m.Status) {
		return model.ErrBadTransition
	}
	return s.st.SetModuleStatus(ctx, id, model.ModuleSealed)
}
func (s *Service) Stats(ctx context.Context) (map[string]int, error) { return s.st.Stats(ctx) }
func (s *Service) Recover(ctx context.Context) error                 { return s.st.Recover(ctx) }

func (s *Service) buildGraph(ctx context.Context, id model.ID) (graph.Graph, error) {
	fns, err := s.st.Functions(ctx, id)
	if err != nil {
		return graph.Graph{}, err
	}
	ins, err := s.st.Imports(ctx, id)
	if err != nil {
		return graph.Graph{}, err
	}
	edges, err := s.st.Edges(ctx, id)
	if err != nil {
		return graph.Graph{}, err
	}
	spec := parser.ModuleSpec{}
	for _, f := range fns {
		spec.Functions = append(spec.Functions, parser.FunctionSpec{Name: f.Name, Exported: f.Exported, Entry: f.Entry})
	}
	for _, in := range ins {
		spec.Imports = append(spec.Imports, parser.ImportSpec{Namespace: in.Namespace, Name: in.Name, Kind: in.Kind, Capability: in.Capability})
	}
	for _, e := range edges {
		spec.Edges = append(spec.Edges, parser.EdgeSpec{From: e.From, To: e.To, Kind: e.Kind, Site: e.Site, Targets: []string{e.To}})
	}
	return graph.Build(spec), nil
}
func (s *Service) moduleLock(id model.ID) *sync.Mutex {
	v, _ := s.locks.LoadOrStore(id, &sync.Mutex{})
	return v.(*sync.Mutex)
}
func keys(values map[string][]string) []string {
	out := make([]string, 0, len(values))
	for k := range values {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func (s *Service) stableFindingID(a model.ID, cap, kind string) string {
	return fmt.Sprintf("%s-%x", a, cap+":"+kind)
}
