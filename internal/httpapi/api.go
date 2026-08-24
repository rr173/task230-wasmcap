package httpapi

import (
	"net/http"

	"task230-signlang/internal/metrics"
	"task230-signlang/internal/model"
	"task230-signlang/internal/service"
)

// API wires the service layer to an HTTP router rooted at /api.
type API struct {
	svc *service.Service
	m   *metrics.Metrics
}

// New builds the API handler.
func New(svc *service.Service, m *metrics.Metrics) *API {
	return &API{svc: svc, m: m}
}

// ServeHTTP implements http.Handler with a /api subtree.
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/samples", a.createSample)
	mux.HandleFunc("GET /api/samples", a.listSamples)
	mux.HandleFunc("GET /api/samples/{id}", a.getSample)
	mux.HandleFunc("POST /api/samples/{id}/speakers", a.addSpeaker)
	mux.HandleFunc("GET /api/samples/{id}/frames", a.listFrames)
	mux.HandleFunc("GET /api/samples/{id}/suggest-spans", a.suggestSpans)
	mux.HandleFunc("POST /api/samples/{id}/segments", a.createSegment)
	mux.HandleFunc("GET /api/samples/{id}/segments", a.listSegments)
	mux.HandleFunc("GET /api/samples/{id}/boundary-stats", a.boundaryStats)
	mux.HandleFunc("POST /api/segments/{id}/opinions", a.submitOpinion)
	mux.HandleFunc("POST /api/segments/{id}/adjudicate", a.adjudicate)
	mux.HandleFunc("GET /api/samples/{id}/divergence", a.divergence)
	mux.HandleFunc("POST /api/samples/{id}/corpus/freeze", a.freezeCorpus)
	mux.HandleFunc("GET /api/samples/{id}/corpus", a.listCorpus)
	mux.HandleFunc("GET /api/metrics", a.metrics)
	mux.HandleFunc("GET /api/selfcheck", a.selfCheck)
	mux.ServeHTTP(w, r)
}

func (a *API) createSample(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSampleReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidArgument)
		return
	}
	sm, _, err := a.svc.ImportSample(r.Context(), req.Name, req.Language, req.FrameRate, req.FrameCount, req.Source, nil)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sm)
}

func (a *API) listSamples(w http.ResponseWriter, r *http.Request) {
	list, err := a.svc.ListSamples(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"samples": list})
}

func (a *API) getSample(w http.ResponseWriter, r *http.Request) {
	sm, err := a.svc.GetSample(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sm)
}

func (a *API) addSpeaker(w http.ResponseWriter, r *http.Request) {
	var req model.AddSpeakerReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidArgument)
		return
	}
	sp, err := a.svc.AddSpeaker(r.Context(), idParam(r, "id"), req.Label, req.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sp)
}

func (a *API) listFrames(w http.ResponseWriter, r *http.Request) {
	frames, err := a.svc.ListFrames(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"frames": frames})
}

func (a *API) suggestSpans(w http.ResponseWriter, r *http.Request) {
	spans, err := a.svc.SuggestSpans(r.Context(), idParam(r, "id"), 8)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"spans": spans})
}

func (a *API) createSegment(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSegmentReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidArgument)
		return
	}
	gs, err := a.svc.ProposeSegment(r.Context(), idParam(r, "id"), model.ID(req.AuthorID), req.StartFrame, req.EndFrame, req.Semantic, req.NonHand)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, gs)
}

func (a *API) listSegments(w http.ResponseWriter, r *http.Request) {
	segs, err := a.svc.ListSegments(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"segments": segs})
}

func (a *API) boundaryStats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.svc.BoundaryStats(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (a *API) submitOpinion(w http.ResponseWriter, r *http.Request) {
	var req model.SubmitOpinionReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidArgument)
		return
	}
	ops, err := a.svc.SubmitOpinion(r.Context(), idParam(r, "id"), model.ID(req.AuthorID), req.StartFrame, req.EndFrame, req.Semantic, req.Rationale)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"opinions": ops})
}

func (a *API) adjudicate(w http.ResponseWriter, r *http.Request) {
	var req model.AdjudicateReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidArgument)
		return
	}
	adj, err := a.svc.Adjudicate(r.Context(), idParam(r, "id"), model.ID(req.ChosenOpID), req.Adjudicator, req.StartFrame, req.EndFrame, req.Semantic, req.Rationale)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, adj)
}

func (a *API) divergence(w http.ResponseWriter, r *http.Request) {
	n, err := a.svc.DivergenceCount(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"divergence": n})
}

func (a *API) freezeCorpus(w http.ResponseWriter, r *http.Request) {
	var req model.FreezeCorpusReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidArgument)
		return
	}
	cv, err := a.svc.FreezeCorpus(r.Context(), idParam(r, "id"), req.Snapshot)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, cv)
}

func (a *API) listCorpus(w http.ResponseWriter, r *http.Request) {
	list, err := a.svc.ListCorpusVersions(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": list})
}

func (a *API) metrics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.m.Snapshot())
}

func (a *API) selfCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
