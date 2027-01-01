package proxyapi

import (
	"encoding/json"
	"net/http"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

var userActions = map[string]string{
	"reset-password":       "reset_password",
	"grant-administrator":  "grant_administrator",
	"revoke-administrator": "revoke_administrator",
	"force-logout":         "force_logout",
	"disable":              "disable_user",
	"enable":               "enable_user",
}

func (h *sessionHandler) changeUser(w http.ResponseWriter, r *http.Request, req proxystate.Request, action, target string) {
	change := proxystate.UserChange{Action: action, Target: target}
	valid := false
	if action == "create_user" {
		var body struct {
			Username string `json:"username"`
		}
		valid = decode(w, r, &body) && body.Username != ""
		change.Username = body.Username
	} else if action == "delete_user" {
		valid = r.ContentLength == 0 && len(r.TransferEncoding) == 0
	} else {
		valid = decode(w, r, &struct{}{})
	}
	if valid && len(r.Header.Values("Idempotency-Key")) == 1 {
		change.Key = r.Header.Get("Idempotency-Key")
	}
	result, err := h.state.ChangeUser(req, change)
	if err != nil {
		id := req.ID
		if result.RequestID != "" {
			id = result.RequestID
		}
		switch err {
		case proxystate.SelfLogoutRequired:
			problem(w, id, 409, err.Error(), "Use logout to end your own sessions", "check_request")
		case proxystate.LastAdministrator:
			problem(w, id, 409, err.Error(), "Another enabled administrator must finish changing their password first", "check_request")
		case proxystate.UserMissing:
			problem(w, id, 404, err.Error(), "User not found", "check_request")
		case proxystate.InvalidUsername:
			problem(w, id, 422, err.Error(), "Choose a username of 1 to 64 characters without control characters or surrounding whitespace", "check_request")
		case proxystate.UsernameTaken, proxystate.KeyConflict:
			problem(w, id, 409, err.Error(), "Username or request key already in use", "check_request")
		default:
			sessionError(w, id, err)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if action == "create_user" {
		w.WriteHeader(http.StatusCreated)
	}
	writeErr := json.NewEncoder(w).Encode(result)
	if result.TemporaryPassword != "" {
		written := writeErr == nil && http.NewResponseController(w).Flush() == nil
		h.state.RecordUserDelivery(req, result.UserID, written)
	}
}
