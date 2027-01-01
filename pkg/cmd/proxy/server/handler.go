package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/hackycy/hackycy-cli/internal/proxyapi"
	webassets "github.com/hackycy/hackycy-cli/web"
)

// NewServerHandler keeps all user API requests, including SSE, on the same
// origin as the console. It owns neither the listener nor the Agent protocol.
func NewServerHandler(api http.Handler) (http.Handler, error) {
	if api == nil {
		return nil, errors.New("proxy server requires a user API handler")
	}
	console, err := webassets.NewProxyConsole()
	if err != nil {
		return nil, err
	}
	user := proxyapi.SameOrigin(api)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			user.ServeHTTP(w, r)
			return
		}
		console.ServeHTTP(w, r)
	}), nil
}
