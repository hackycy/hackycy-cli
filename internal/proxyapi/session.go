package proxyapi

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	strictjson "github.com/go-json-experiment/json"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

func decode(w http.ResponseWriter, r *http.Request, body any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	return err == nil && bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) &&
		strictjson.Unmarshal(data, body, strictjson.RejectUnknownMembers(true)) == nil
}

type endpoint struct{ method, action string }

var routes = map[string]endpoint{
	"/api/v1/environments": {"GET", "list_environments"},
	"/api/v1/users":        {"GET", "list_users"},
	"/api/v1/session":      {"GET", "initialize_session"},
	"/api/v1/login":        {"POST", "login"},
	"/api/v1/me":           {"GET", "me"},
	"/api/v1/password":     {"POST", "change_password"},
	"/api/v1/activity":     {"POST", "activity"},
	"/api/v1/logout":       {"POST", "logout"},
}

func routeFor(r *http.Request) (endpoint, string) {
	if id, ok := strings.CutPrefix(r.URL.Path, "/api/v1/environments/"); ok && id != "" && !strings.Contains(id, "/") {
		if r.Method == "PUT" {
			return endpoint{"PUT", "update_environment"}, id
		}
		return endpoint{"GET", "get_environment"}, id
	}
	if r.URL.Path == "/api/v1/environments" && r.Method == "POST" {
		return endpoint{"POST", "create_environment"}, ""
	}
	if r.URL.Path == "/api/v1/users" && r.Method == "POST" {
		return endpoint{"POST", "create_user"}, ""
	}
	if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/users/"); ok {
		id, op, found := strings.Cut(rest, "/")
		if id != "" && !found {
			return endpoint{"DELETE", "delete_user"}, id
		}
		if id != "" && found && userActions[op] != "" {
			return endpoint{"POST", userActions[op]}, id
		}
	}
	return routes[r.URL.Path], ""
}

func (h *sessionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, target := routeFor(r)
	if route.action == "" {
		NotFound(w, r)
		return
	}
	if r.Method != route.method {
		if route.action == "list_users" || route.action == "list_environments" {
			route.method = "GET, POST"
		}
		if route.action == "get_environment" {
			route.method = "GET, PUT"
		}
		w.Header().Set("Allow", route.method)
		reject(h, w, r, 405, "method_not_allowed", "Use "+route.method)
		return
	}
	req := proxystate.Request{ID: rand.Text(), Source: "script"}
	if browser(r) {
		req.Source = "browser"
	}
	if !h.credentials(r, &req) {
		reject(h, w, r, 403, "invalid_credentials", "Check authentication method and CSRF token")
		return
	}
	if route.action == "create_environment" || route.action == "update_environment" {
		h.changeEnvironment(w, r, req, target)
		return
	}
	if target != "" && route.action != "get_environment" || route.action == "create_user" {
		h.changeUser(w, r, req, route.action, target)
		return
	}
	invalid := func() { sessionError(w, req.ID, h.state.InvalidInput(req, route.action)) }
	result := map[string]any{"requestId": req.ID}
	var err error
	switch route.action {
	case "get_environment":
		result["environment"], err = h.state.Environment(req, target)
	case "list_environments":
		result["environments"], err = h.state.Environments(req)
	case "list_users":
		result["users"], err = h.state.Users(req)
	case "initialize_session":
		if r.Header.Get("Origin") == "" && r.Header.Get("Sec-Fetch-Site") != "same-origin" {
			reject(h, w, r, 403, "origin_forbidden", "Same origin required")
			return
		}
		if req.Token == "" {
			req.Token = rand.Text()
			setCookie(w, r, req.Token)
		}
		result["status"], err = h.state.BrowserStatus(req)
		result["csrfToken"] = h.csrf(r, req.Token)
	case "login":
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if !decode(w, r, &body) || body.Username == "" || body.Password == "" {
			invalid()
			return
		}
		var token string
		token, result["status"], err = h.state.Login(req, body.Username, body.Password)
		if err == nil {
			if req.Source == "browser" {
				setCookie(w, r, token)
				result["csrfToken"] = h.csrf(r, token)
			} else {
				result["token"] = token
			}
		}
	case "change_password":
		var body struct {
			CurrentPassword string `json:"currentPassword"`
			NewPassword     string `json:"newPassword"`
		}
		if !decode(w, r, &body) || body.CurrentPassword == "" || body.NewPassword == "" {
			invalid()
			return
		}
		result["cleanupPending"], err = h.state.ChangePassword(req, body.CurrentPassword, body.NewPassword)
	case "logout":
		var body struct {
			Scope proxystate.LogoutScope `json:"scope"`
		}
		if !decode(w, r, &body) {
			invalid()
			return
		}
		err = h.state.Logout(req, body.Scope)
	case "activity", "me":
		if route.action == "activity" && !decode(w, r, &struct{}{}) {
			invalid()
			return
		}
		result["user"], err = h.state.Current(req, route.action == "activity")
	}
	if err != nil {
		sessionError(w, req.ID, err)
		return
	}
	if req.Source == "browser" && (route.action == "change_password" || route.action == "logout") {
		setCookie(w, r, "")
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func sessionError(w http.ResponseWriter, id string, err error) {
	switch {
	case errors.Is(err, proxystate.EnvironmentMissing):
		problem(w, id, 404, err.Error(), "Environment not found", "check_request")
	case errors.Is(err, proxystate.ErrAdministrator):
		problem(w, id, 403, "administrator_required", "Control plane administrator required", "check_session")
	case errors.Is(err, proxystate.ErrRestrictionPending):
		problem(w, id, 503, "restriction_pending", "Account access blocked. Permanent restriction pending", "contact_operator")
	case errors.Is(err, proxystate.ErrLogoutPending):
		problem(w, id, 503, "logout_pending", "Session access blocked. Logout audit pending", "contact_operator")
	case errors.Is(err, proxystate.ErrInvalidRequest):
		problem(w, id, 400, "invalid_request", "Invalid request", "check_request")
	case errors.Is(err, proxystate.ErrUnauthorized):
		problem(w, id, 401, "unauthorized", "Invalid credentials or session", "login")
	case errors.Is(err, proxystate.ErrWrongPassword):
		problem(w, id, 403, "wrong_password", "Incorrect current password", "check_password")
	case errors.Is(err, proxystate.ErrInvalidPassword):
		problem(w, id, 422, "invalid_password", "Choose a different nonblank password of at most 72 bytes", "change_password")
	case errors.Is(err, proxystate.ErrChangeRequired):
		problem(w, id, 403, "password_change_required", "Password change required", "change_password")
	default:
		problem(w, id, 503, "session_unavailable", "Session storage or audit unavailable", "check_session")
	}
}
