package httpapi

import (
	"encoding/json"
	"net/http"
	"task230-wasmcap/internal/model"
	"task230-wasmcap/internal/policy"
	"task230-wasmcap/internal/service"
)

type API struct {
	svc *service.Service
	mux *http.ServeMux
}

func New(svc *service.Service) *API {
	a := &API{svc: svc, mux: http.NewServeMux()}
	a.routes()
	return a
}
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }

func (a *API) routes() {
	a.mux.HandleFunc("POST /api/modules", a.createModule)
	a.mux.HandleFunc("GET /api/modules", a.listModules)
	a.mux.HandleFunc("GET /api/modules/{id}", a.getModule)
	a.mux.HandleFunc("POST /api/modules/{id}/parse", a.parseModule)
	a.mux.HandleFunc("GET /api/modules/{id}/imports", a.listImports)
	a.mux.HandleFunc("GET /api/modules/{id}/functions", a.listFunctions)
	a.mux.HandleFunc("GET /api/modules/{id}/edges", a.listEdges)
	a.mux.HandleFunc("GET /api/modules/{id}/graph", a.graph)
	a.mux.HandleFunc("POST /api/modules/{id}/policies", a.createPolicy)
	a.mux.HandleFunc("GET /api/modules/{id}/policies", a.listPolicies)
	a.mux.HandleFunc("POST /api/policies/{id}/activate", a.activatePolicy)
	a.mux.HandleFunc("POST /api/modules/{id}/analyze", a.analyze)
	a.mux.HandleFunc("GET /api/modules/{id}/analysis", a.latestAnalysis)
	a.mux.HandleFunc("GET /api/analyses/{id}", a.analysis)
	a.mux.HandleFunc("GET /api/modules/{id}/findings", a.findings)
	a.mux.HandleFunc("POST /api/findings/{id}/acknowledge", a.acknowledge)
	a.mux.HandleFunc("POST /api/findings/{id}/suppress", a.suppress)
	a.mux.HandleFunc("GET /api/modules/{id}/capabilities", a.capabilities)
	a.mux.HandleFunc("POST /api/modules/{id}/proofs", a.createProof)
	a.mux.HandleFunc("GET /api/modules/{id}/proofs", a.proofs)
	a.mux.HandleFunc("GET /api/proofs/{id}", a.proof)
	a.mux.HandleFunc("POST /api/modules/{id}/seal", a.seal)
	a.mux.HandleFunc("GET /api/stats", a.stats)
	a.mux.HandleFunc("GET /api/health", a.health)
	a.mux.HandleFunc("GET /api/selfcheck", a.selfcheck)
}

func (a *API) createModule(w http.ResponseWriter, r *http.Request) {
	var req model.CreateModuleRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalid)
		return
	}
	m, err := a.svc.CreateModule(r.Context(), req.Name, req.Source)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, m)
}
func (a *API) listModules(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Modules(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) getModule(w http.ResponseWriter, r *http.Request) {
	m, err := a.svc.Module(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, m)
}
func (a *API) parseModule(w http.ResponseWriter, r *http.Request) {
	err := a.svc.ParseModule(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "parsed"})
}
func (a *API) listImports(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Imports(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) listFunctions(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Functions(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) listEdges(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Edges(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) graph(w http.ResponseWriter, r *http.Request) {
	id := model.ID(r.PathValue("id"))
	f, err := a.svc.Functions(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	e, err := a.svc.Edges(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"functions": f, "edges": e})
}
func (a *API) createPolicy(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePolicyRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalid)
		return
	}
	p, err := a.svc.CreatePolicy(r.Context(), model.ID(r.PathValue("id")), policy.Rules{Allow: req.Allow, Deny: req.Deny, RejectUnknown: req.RejectUnknown})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, p)
}
func (a *API) listPolicies(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Policies(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) activatePolicy(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.ActivatePolicy(r.Context(), model.ID(r.PathValue("id"))); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "active"})
}
func (a *API) analyze(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Analyze(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) latestAnalysis(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.LatestAnalysis(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) analysis(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Analysis(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) findings(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Findings(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) acknowledge(w http.ResponseWriter, r *http.Request) {
	a.updateFinding(w, r, model.FindingAcknowledged)
}
func (a *API) suppress(w http.ResponseWriter, r *http.Request) {
	a.updateFinding(w, r, model.FindingSuppressed)
}
func (a *API) updateFinding(w http.ResponseWriter, r *http.Request, status string) {
	if err := a.svc.ResolveFinding(r.Context(), model.ID(r.PathValue("id")), status); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": status})
}
func (a *API) capabilities(w http.ResponseWriter, r *http.Request) { a.latestCapabilities(w, r) }
func (a *API) latestCapabilities(w http.ResponseWriter, r *http.Request) {
	a0, err := a.svc.LatestAnalysis(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	var values []string
	if err = json.Unmarshal([]byte(a0.CapabilityJSON), &values); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"capabilities": values, "analysis_id": a0.ID})
}
func (a *API) createProof(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.CreateProof(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, v)
}
func (a *API) proofs(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Proofs(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) proof(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Proof(r.Context(), model.ID(r.PathValue("id")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) seal(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Seal(r.Context(), model.ID(r.PathValue("id"))); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": model.ModuleSealed})
}
func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Stats(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "wasmcap"})
}
func (a *API) selfcheck(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.Stats(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "stats": v})
}
