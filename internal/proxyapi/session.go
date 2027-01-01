package proxyapi

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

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

var routes = map[string]struct{ method, action string }{
	"/api/v1/session":  {"GET", "initialize_session"},
	"/api/v1/login":    {"POST", "login"},
	"/api/v1/me":       {"GET", "me"},
	"/api/v1/password": {"POST", "change_password"},
	"/api/v1/activity": {"POST", "activity"},
	"/api/v1/logout":   {"POST", "logout"},
}

func (h *sessionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, ok := routes[r.URL.Path]
	if !ok {
		NotFound(w, r)
		return
	}
	if r.Method != route.method {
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
	invalid := func() { reject(h, w, r, 400, "invalid_request", "Check request fields and JSON content type") }
	result := map[string]any{"requestId": req.ID}
	var err error
	switch route.action {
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
		var change bool
		token, change, err = h.state.Login(req, body.Username, body.Password)
		if err == nil {
			if req.Source == "browser" {
				setCookie(w, r, token)
				result["csrfToken"] = h.csrf(r, token)
			} else {
				result["token"] = token
			}
			result["status"] = "authenticated"
			if change {
				result["status"] = "password_change_required"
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
			Scope string `json:"scope"`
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
