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

type endpoint struct {
	method, action string
	change         func(*sessionHandler, http.ResponseWriter, *http.Request, proxystate.Request, string, string)
}

var routes = map[string][]endpoint{
	"/api/v1/environments": {{"GET", "list_environments", nil}, {"POST", "create_environment", (*sessionHandler).changeEnvironment}},
	"/api/v1/users":        {{"GET", "list_users", nil}, {"POST", "create_user", (*sessionHandler).changeUser}},
	"/api/v1/session":      {{"GET", "initialize_session", nil}},
	"/api/v1/login":        {{"POST", "login", nil}},
	"/api/v1/me":           {{"GET", "me", nil}},
	"/api/v1/me/events":    {{"GET", "me_events", (*sessionHandler).streamEvents}},
	"/api/v1/password":     {{"POST", "change_password", nil}},
	"/api/v1/activity":     {{"POST", "activity", nil}},
	"/api/v1/logout":       {{"POST", "logout", nil}},
}

func routesFor(path string) ([]endpoint, string) {
	if rest, ok := strings.CutPrefix(path, "/api/v1/environments/"); ok {
		id, op, found := strings.Cut(rest, "/")
		if id != "" && !found {
			return []endpoint{{"GET", "get_environment", nil}, {"PUT", "update_environment", (*sessionHandler).changeEnvironment}}, id
		}
		if id != "" && op == "members" {
			return []endpoint{
				{"GET", "list_environment_members", nil},
				{"PUT", "set_environment_role", (*sessionHandler).changeMember},
				{"DELETE", "revoke_environment_role", (*sessionHandler).changeMember},
			}, id
		}
		if id != "" && op == "events" {
			return []endpoint{{"GET", "environment_events", (*sessionHandler).streamEvents}}, id
		}
	}
	if rest, ok := strings.CutPrefix(path, "/api/v1/users/"); ok {
		id, op, found := strings.Cut(rest, "/")
		if id != "" && !found {
			return []endpoint{{"DELETE", "delete_user", (*sessionHandler).changeUser}}, id
		}
		if id != "" && found && userActions[op] != "" {
			return []endpoint{{"POST", userActions[op], (*sessionHandler).changeUser}}, id
		}
	}
	return routes[path], ""
}

func routeFor(r *http.Request) (endpoint, string, string) {
	options, target := routesFor(r.URL.Path)
	if len(options) == 0 {
		return endpoint{}, "", ""
	}
	for _, route := range options {
		if route.method == r.Method {
			return route, target, ""
		}
	}
	var allowed []string
	for _, route := range options {
		allowed = append(allowed, route.method)
	}
	return options[0], target, strings.Join(allowed, ", ")
}

func (h *sessionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, target, allow := routeFor(r)
	if route.action == "" {
		NotFound(w, r)
		return
	}
	if allow != "" {
		w.Header().Set("Allow", allow)
		reject(h, w, r, 405, "method_not_allowed", "Use "+allow)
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
	if route.change != nil {
		route.change(h, w, r, req, route.action, target)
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
	case "list_environment_members":
		result["environmentId"] = target
		result["members"], err = h.state.Members(req, target)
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
	case errors.Is(err, proxystate.EnvironmentForbidden):
		problem(w, id, 403, "environment_forbidden", "Environment administrator required", "check_session")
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
