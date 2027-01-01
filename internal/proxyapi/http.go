// Package proxyapi owns the proxy control plane's user HTTP protocol.
package proxyapi

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

// SameOrigin checks browser provenance before handing the request, including
// its unmodified token, to the API for session-bound CSRF verification.
// Script clients without browser credentials or metadata use their own login.
func SameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")

		origins := r.Header.Values("Origin")
		site := r.Header.Get("Sec-Fetch-Site")
		if len(origins) > 1 || (len(origins) == 1 && origins[0] != origin(r)) ||
			(site != "" && site != "same-origin" && site != "none") {
			reject(next, w, r, http.StatusForbidden, "origin_forbidden", "Same origin required")
			return
		}

		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if browser(r) && (len(origins) == 0 || strings.TrimSpace(r.Header.Get("X-CSRF-Token")) == "") {
				reject(next, w, r, http.StatusForbidden, "csrf_required", "Same origin and CSRF token required")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// NotFound is the fallback for unregistered user API and event routes.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "API route not found")
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	problem(w, rand.Text(), status, code, message, "check_request")
}
func problem(w http.ResponseWriter, id string, status int, code, message, next string) {
	problemField(w, id, status, code, message, next, "")
}

func problemField(w http.ResponseWriter, id string, status int, code, message, next, field string) {
	w.Header().Set("Content-Type", "application/json")
	details := map[string]string{}
	switch {
	case field != "":
		details["field"] = field
	case code == "invalid_environment_name" || code == "environment_name_taken":
		details["field"] = "name"
	case code == "invalid_username" || code == "username_taken":
		details["field"] = "username"
	case code == "invalid_role":
		details["field"] = "role"
	case code == "duplicate_administrator":
		details["field"] = "administrators"
	case code == "idempotency_conflict":
		details["field"] = "Idempotency-Key"
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"requestId": id,
		"error": map[string]any{
			"code": code, "message": message, "retryable": false, "nextAction": next, "details": details,
		},
	})
}

func origin(r *http.Request) string {
	if r.TLS != nil {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

func reject(next http.Handler, w http.ResponseWriter, r *http.Request, status int, code, message string) {
	id := rand.Text()
	if h, ok := next.(*sessionHandler); ok {
		route, _, _ := routeFor(r)
		action := route.action
		if action == "" {
			action = "user_api"
		}
		source := "script"
		if browser(r) {
			source = "browser"
		}
		if err := h.state.Reject(proxystate.Request{ID: id, Source: source}, action, code); err != nil {
			sessionError(w, id, err)
			return
		}
	}
	problem(w, id, status, code, message, "check_request")
}
