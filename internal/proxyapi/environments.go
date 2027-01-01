package proxyapi

import (
	"encoding/json"
	"net/http"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

func (h *sessionHandler) changeEnvironment(w http.ResponseWriter, r *http.Request, req proxystate.Request, _, target string) {
	var change proxystate.EnvironmentChange
	var key string
	if target == "" {
		// Omitted descriptions default to empty. An explicit JSON null is
		// malformed and must not silently clear a saved description.
		body := struct {
			Name           *string  `json:"name"`
			Description    *string  `json:"description"`
			Administrators []string `json:"administrators"`
		}{Description: new(string)}
		if decode(w, r, &body) && body.Name != nil && body.Description != nil && len(r.Header.Values("Idempotency-Key")) == 1 {
			change = proxystate.EnvironmentChange{Name: *body.Name, Description: *body.Description, Administrators: body.Administrators}
			key = r.Header.Get("Idempotency-Key")
		}
	} else {
		body := struct {
			Name        *string `json:"name"`
			Description *string `json:"description"`
		}{Description: new(string)}
		if decode(w, r, &body) && body.Name != nil && body.Description != nil && len(r.Header.Values("Idempotency-Key")) == 1 {
			change = proxystate.EnvironmentChange{Name: *body.Name, Description: *body.Description}
			key = r.Header.Get("Idempotency-Key")
		}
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
		case proxystate.UnknownEnvironmentAdministrator:
			problemField(w, id, 422, err.Error(), "One or more administrator usernames do not exist", "check_request", "administrators")
		case proxystate.DuplicateEnvironmentAdministrator:
			problem(w, id, 422, err.Error(), "Administrator usernames must be unique", "check_request")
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
