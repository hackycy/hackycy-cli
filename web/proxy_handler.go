package webassets

import (
	_ "embed"
	"net/http"
	"regexp"
	"strings"
)

const proxyCSP = "default-src 'self'; connect-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'"

// The Vite development server uses the same allowlist.
//
//go:embed proxy/pages.txt
var proxyPages string

var proxyPage = regexp.MustCompile(strings.TrimSpace(proxyPages))

// NewProxyConsole serves only the embedded console. The management listener
// dispatches the user protocol, including event streams, before this handler.
func NewProxyConsole() (http.Handler, error) {
	site, err := Load("proxy")
	if err != nil {
		return nil, err
	}
	return proxyConsole(site), nil
}

func proxyConsole(site *Site) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawPath == "" && site.ServeAsset(w, r) {
			return
		}
		if r.URL.RawPath != "" || !proxyPage.MatchString(r.URL.Path) {
			writeReadinessRouteError(w, http.StatusNotFound, "NOT_FOUND", "Route not found")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeReadinessRouteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use GET")
			return
		}
		site.ServeShell(w, r, proxyCSP)
	})
}
