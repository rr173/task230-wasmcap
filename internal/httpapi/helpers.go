package httpapi

import (
	"encoding/json"
	"net/http"

	"task230-signlang/internal/model"
)

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// readJSON decodes a JSON request body into v.
func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
}

// errorStatus maps a domain error to an HTTP status code.
func errorStatus(err error) int {
	switch {
	case model.IsNotFound(err):
		return http.StatusNotFound
	case err == model.ErrInvalidArgument, err == model.ErrOutOfRange, err == model.ErrUnknownSpeaker:
		return http.StatusBadRequest
	case err == model.ErrConflict, err == model.ErrStaleVersion:
		return http.StatusConflict
	case err == model.ErrFrozen, err == model.ErrBadTransition:
		return http.StatusLocked
	default:
		return http.StatusInternalServerError
	}
}

// writeError writes a JSON error envelope.
func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, errorStatus(err), map[string]any{"error": err.Error()})
}

// idParam extracts the trailing path segment as a model.ID.
func idParam(r *http.Request, key string) model.ID {
	return model.ID(r.PathValue(key))
}
