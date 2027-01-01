package proxyapi

import (
	"encoding/json"
	"net/http"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

func (h *sessionHandler) changeMember(w http.ResponseWriter, r *http.Request, req proxystate.Request, action, target string) {
	var key, username, role string
	valid := false
	if action == "set_environment_role" {
		body := struct {
			Username string  `json:"username"`
			Role     *string `json:"role"`
		}{}
		if decode(w, r, &body) && body.Username != "" && body.Role != nil && len(r.Header.Values("Idempotency-Key")) == 1 {
			key, username, role, valid = r.Header.Get("Idempotency-Key"), body.Username, *body.Role, true
		}
	} else {
		body := struct {
			Username string `json:"username"`
		}{}
		if decode(w, r, &body) && body.Username != "" && len(r.Header.Values("Idempotency-Key")) == 1 {
			key, username, valid = r.Header.Get("Idempotency-Key"), body.Username, true
		}
	}
	var result proxystate.MemberResult
	var err error
	if action == "set_environment_role" {
		if !valid {
			key, username, role = "", "", ""
		}
		result, err = h.state.SetMemberRole(req, target, key, username, role)
	} else {
		if !valid {
			key, username = "", ""
		}
		result, err = h.state.RemoveMember(req, target, key, username)
	}
	if err != nil {
		id := result.RequestID
		if id == "" {
			id = req.ID
		}
		switch err {
		case proxystate.EnvironmentForbidden:
			problem(w, id, 403, err.Error(), "Environment administrator required", "check_session")
		case proxystate.InvalidRole:
			problem(w, id, 422, err.Error(), "Choose viewer, editor or administrator", "check_request")
		case proxystate.MemberUserMissing:
			problemField(w, id, 422, err.Error(), "No account matches that exact username", "check_request", "username")
		case proxystate.KeyConflict:
			problem(w, id, 409, err.Error(), "Request key already used for a different operation", "check_request")
		default:
			sessionError(w, id, err)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
