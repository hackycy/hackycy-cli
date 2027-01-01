package proxyapi

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

const cookieName = "ycy_proxy_session"

type sessionHandler struct {
	state *proxystate.State
	key   [32]byte
}

func Sessions(state *proxystate.State) http.Handler {
	h := &sessionHandler{state: state}
	rand.Read(h.key[:])
	return h
}

// This key lasts for one server run. A reload obtains a fresh proof for
// the existing cookie without renewing or modifying its authenticated session.
func (h *sessionHandler) csrf(r *http.Request, token string) string {
	mac := hmac.New(sha256.New, h.key[:])
	mac.Write([]byte(origin(r) + "\x00" + token))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func setCookie(w http.ResponseWriter, r *http.Request, token string) {
	cookie := &http.Cookie{Name: cookieName, Value: token, Path: "/api/v1", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode}
	if token == "" {
		cookie.MaxAge = -1
	}
	http.SetCookie(w, cookie)
}

func browser(r *http.Request) bool {
	return r.Header.Get("Cookie") != "" || r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") != "" || r.Header.Get("Sec-Fetch-Mode") != "" || r.Header.Get("X-CSRF-Token") != ""
}

func (h *sessionHandler) credentials(r *http.Request, req *proxystate.Request) bool {
	auth := r.Header.Values("Authorization")
	if req.Source == "script" {
		if len(auth) == 0 {
			return true
		}
		scheme, token, _ := strings.Cut(auth[0], " ")
		if len(auth) != 1 || !strings.EqualFold(scheme, "Bearer") || token == "" {
			return false
		}
		req.Token = token
		return true
	}
	cookies := r.CookiesNamed(cookieName)
	if len(auth) != 0 || len(cookies) > 1 {
		return false
	}
	if len(cookies) == 1 {
		req.Token = cookies[0].Value
	}
	if r.Method == "GET" {
		return true
	}
	proof := r.Header.Values("X-CSRF-Token")
	return req.Token != "" && len(proof) == 1 && hmac.Equal([]byte(proof[0]), []byte(h.csrf(r, req.Token)))
}
