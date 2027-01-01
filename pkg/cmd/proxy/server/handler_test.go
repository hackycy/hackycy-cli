package server_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/pkg/cmd/proxy/server"
)

func TestManagementHandlerPreservesUserProtocol(t *testing.T) {
	const event = "id: 17\nevent: changed\ndata: {}\n\n"
	const denial = `{"error":{"code":"forbidden"}}`
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/me/events", "/api/v1/environments/env_A/events":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, event)
			w.(http.Flusher).Flush()
		case "/api/v1/me":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, denial)
		default:
			w.Header().Set("Allow", "GET")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	handler, err := server.NewServerHandler(api)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/me/events", "/api/v1/environments/env_A/events?since=16"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || !w.Flushed || w.Header().Get("Content-Type") != "text/event-stream" || w.Body.String() != event {
			t.Fatalf("GET %s returned %d, %v, %q", path, w.Code, w.Header(), w.Body)
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
	if w.Code != http.StatusForbidden || w.Body.String() != denial || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("protocol error changed: %d, %v, %q", w.Code, w.Header(), w.Body)
	}
	for _, path := range []string{"/api", "/api/v1/unknown"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodOptions, path, nil))
		if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET" || w.Body.Len() != 0 {
			t.Fatalf("OPTIONS %s returned %d, %v, %q", path, w.Code, w.Header(), w.Body)
		}
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/environments/env_A/hosts", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "代理管理台") {
		t.Fatalf("deep link returned %d, %q", w.Code, w.Body)
	}
}

func TestManagementUserRequestOrigin(t *testing.T) {
	handler, err := server.NewServerHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.Header.Get("X-CSRF-Token") != "bound" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, origin, token string
		status                int
	}{
		{"GET", "http://example.com", "", 204},
		{"GET", "http://example.com:5175", "", 403},
		{"POST", "http://example.com", "bound", 204},
		{"POST", "https://example.com", "bound", 403},
		{"POST", "http://other.example", "bound", 403},
		{"POST", "null", "bound", 403},
		{"POST", "", "bound", 403},
		{"POST", "http://example.com", "", 403},
		{"POST", "http://example.com", "wrong", 401},
	} {
		r := httptest.NewRequest(tc.method, "/api/v1/me?token=secret", nil)
		r.Header.Set("Cookie", "sid=secret")
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		r.Header.Set("X-CSRF-Token", tc.token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.status || strings.Contains(w.Body.String(), "secret") || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s from %q with token %q: got %d, want %d", tc.method, tc.origin, tc.token, w.Code, tc.status)
		}
	}
}
