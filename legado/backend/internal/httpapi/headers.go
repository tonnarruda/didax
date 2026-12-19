package httpapi

import (
	"net/http"
	"path/filepath"
	"strings"
)

const (
	headerCSP  = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
	headerHSTS = "max-age=31536000; includeSubDomains"
)

func attachmentDisposition(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		if r == '"' || r == '\r' || r == '\n' || r == '\\' {
			return -1
		}
		return r
	}, name)
	if name == "" || name == "." {
		name = "download"
	}
	return `attachment; filename="` + name + `"`
}

// securityHeaders aplica cabeçalhos de superfície em todas as respostas.
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", headerCSP)
		if s.hsts {
			h.Set("Strict-Transport-Security", headerHSTS)
		}
		next.ServeHTTP(w, r)
	})
}
