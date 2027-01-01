package proxyapi

import (
	"encoding/json"
	"net/http"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

func (h *sessionHandler) changeEnvironment(w http.ResponseWriter, r *http.Request, req proxystate.Request, target string) {
	var change proxystate.EnvironmentChange
	var key string
	if decode(w, r, &change) && len(r.Header.Values("Idempotency-Key")) == 1 {
		key = r.Header.Get("Idempotency-Key")
	}
	result, err := h.state.ChangeEnvironment(req, target, key, change)
	if err != nil {
		id := result.RequestID
		if id == "" {
			id = req.ID
		}
		switch err {
		case proxystate.EnvironmentForbidden:
			problem(w, id, 403, err.Error(), "Control plane administrator required", "check_session")
		case proxystate.InvalidEnvironmentName:
			problem(w, id, 422, err.Error(), "Choose a nonblank environment name without control characters", "check_request")
		case proxystate.EnvironmentNameTaken, proxystate.KeyConflict:
			problem(w, id, 409, err.Error(), "Environment name or request key already in use", "check_request")
		default:
			sessionError(w, id, err)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if target == "" {
		w.WriteHeader(http.StatusCreated)
	}
	_ = json.NewEncoder(w).Encode(result)
}
