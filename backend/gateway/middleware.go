package gateway

import (
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// RequestIDHeader carrega o request id na entrada e na saída (BR-13).
const RequestIDHeader = "X-Request-Id"

// Request id recebido do cliente só é aceito se for curto e sem caracteres que
// quebrem log ou cabeçalho; senão é trocado por um gerado.
var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// requestID garante um request id em todo request (BR-13) e o grava no
// RequestContext, que a autenticação completa depois.
func requestID(gen sys.IDGen, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validRequestID.MatchString(id) {
			id = gen.NewID()
		}
		w.Header().Set(RequestIDHeader, id)
		ctx := reqctx.With(r.Context(), reqctx.RequestContext{RequestID: id})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// statusRecorder guarda o status escrito para o log de acesso.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.written {
		s.status, s.written = code, true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if !s.written {
		s.status, s.written = http.StatusOK, true
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// accessLog registra um log por request. O usuário vem do RequestContext que a
// autenticação gravou, lido por um ponteiro compartilhado.
func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		holder := &identityHolder{}
		next.ServeHTTP(rec, r.WithContext(withIdentityHolder(r.Context(), holder)))

		status := rec.status
		if !rec.written {
			status = http.StatusOK
		}
		rc, _ := reqctx.From(r.Context())
		level := slog.LevelInfo
		if status >= 500 {
			level = slog.LevelError
		}
		slog.Log(r.Context(), level, "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", rc.RequestID,
			"user_id", holder.userID,
		)
	})
}

// recoverPanics converte pânico em 500 com o envelope, sem stack na resposta (BR-04).
func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w}
		defer func() {
			p := recover()
			if p == nil {
				return
			}
			if p == http.ErrAbortHandler {
				panic(p) // o servidor trata: aborta a conexão sem log de pânico
			}
			rc, _ := reqctx.From(r.Context())
			slog.ErrorContext(r.Context(), "pânico em handler",
				"panic", fmt.Sprint(p),
				"stack", string(debug.Stack()),
				"request_id", rc.RequestID,
				"method", r.Method,
				"path", r.URL.Path,
			)
			if rec.written {
				// Resposta já começou: não há como trocar o status.
				return
			}
			httpx.WriteError(rec, r, fmt.Errorf("pânico: %v", p))
		}()
		next.ServeHTTP(rec, r)
	})
}

// authenticate aplica o Authenticator em toda rota exceto o healthz (BR-11).
func authenticate(auth Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == HealthPath {
			next.ServeHTTP(w, r)
			return
		}
		rc, err := auth.Authenticate(r)
		if err == nil && !rc.Authenticated() {
			err = errs.NewUnauthenticated("")
		}
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		prev, _ := reqctx.From(r.Context())
		rc.RequestID = prev.RequestID
		if h := identityHolderFrom(r.Context()); h != nil {
			h.userID = rc.UserID
		}
		next.ServeHTTP(w, r.WithContext(reqctx.With(r.Context(), rc)))
	})
}

// requirePlatformAdmin barra quem não é platform admin em /api/v1/backoffice (BR-12).
func requirePlatformAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isBackoffice(r.URL.Path) {
			rc, _ := reqctx.From(r.Context())
			if !rc.IsPlatformAdmin {
				httpx.WriteError(w, r, errs.NewForbidden("acesso restrito à equipe da plataforma"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func isBackoffice(path string) bool {
	return path == BackofficePrefix || strings.HasPrefix(path, BackofficePrefix+"/")
}
