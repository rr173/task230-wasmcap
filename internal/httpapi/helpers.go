package httpapi

import (
	"encoding/json"
	"net/http"
	"task230-wasmcap/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func readJSON(r *http.Request, value any) error { return json.NewDecoder(r.Body).Decode(value) }
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch err {
	case model.ErrNotFound:
		status = 404
	case model.ErrInvalid, model.ErrEmptyEntry, model.ErrUnknownTarget:
		status = 400
	case model.ErrDuplicate, model.ErrConflict, model.ErrAnalysisBusy, model.ErrBadTransition, model.ErrSealed, model.ErrPolicyMissing:
		status = 409
	}
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
