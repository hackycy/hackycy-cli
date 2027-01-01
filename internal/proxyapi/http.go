// Package proxyapi owns the proxy control plane's user HTTP protocol.
package proxyapi

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"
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

		scheme := "http://"
		if r.TLS != nil {
			scheme = "https://"
		}
		origins := r.Header.Values("Origin")
		site := r.Header.Get("Sec-Fetch-Site")
		if len(origins) > 1 || (len(origins) == 1 && origins[0] != scheme+r.Host) ||
			(site != "" && site != "same-origin" && site != "none") {
			writeError(w, http.StatusForbidden, "origin_forbidden", "Same origin required")
			return
		}
		browser := len(origins) != 0 || site != "" || r.Header.Get("Cookie") != ""
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if browser && (len(origins) == 0 || strings.TrimSpace(r.Header.Get("X-CSRF-Token")) == "") {
				writeError(w, http.StatusForbidden, "csrf_required", "Same origin and CSRF token required")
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
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"requestId": rand.Text(),
		"error": map[string]any{
			"code": code, "message": message, "retryable": false, "nextAction": "check_request", "details": map[string]any{},
		},
	})
}
