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

// tagRoute grava no contexto a rota casada, para os logs não registrarem o caminho real.
func tagRoute(router *Router, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := router.mux.Handler(r)
		next.ServeHTTP(w, r.WithContext(httpx.WithRoute(r.Context(), pattern)))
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
			"route", httpx.LogRoute(r),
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
				"route", httpx.LogRoute(r),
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

// authenticate aplica o Authenticator (BR-24). Em rota pública (BR-25) a credencial é
// opcional: válida identifica o usuário; ausente ou inválida segue anônima.
func authenticate(auth Authenticator, router *Router, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		public := router.isPublic(r)
		rc, err := auth.Authenticate(r)
		if err == nil && !rc.Authenticated() {
			err = errs.NewUnauthenticated("")
		}
		if err != nil {
			if public {
				next.ServeHTTP(w, r)
				return
			}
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

// SchoolHeader leva a escola ativa (SPEC-002 BR-26, D-10).
const SchoolHeader = "X-School-Id"

// requiresSchool diz se a rota exige escola ativa: /schools/current/** e /ai/** (RF-GW-02).
func requiresSchool(path string) bool {
	return under(path, "/api/v1/schools/current") || under(path, "/api/v1/ai")
}

func under(path, root string) bool { return path == root || strings.HasPrefix(path, root+"/") }

// activeSchool confere a escola ativa (BR-26..BR-28, BR-30). Com verificador, o
// X-School-Id é obrigatório nas rotas da escola e conferido em qualquer rota em que
// vier; o papel vem do vínculo ACTIVE. Sem verificador (dev), a escola e o papel já
// vieram do Authenticator e só a presença é exigida.
func activeSchool(v MembershipVerifier, router *Router, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rc, _ := reqctx.From(r.Context())
		if !rc.Authenticated() {
			next.ServeHTTP(w, r) // rota pública anônima: sem escola
			return
		}
		needed := requiresSchool(r.URL.Path)
		if v == nil {
			if needed && rc.ActiveSchoolID == "" {
				httpx.WriteError(w, r, errs.NewInvalid("schoolId", errs.ReasonRequired))
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		// Com verificador, escola e papel só valem se vierem do vínculo conferido.
		rc.ActiveSchoolID, rc.Role = "", ""
		school := strings.TrimSpace(r.Header.Get(SchoolHeader))
		switch {
		case school == "" && needed:
			httpx.WriteError(w, r, errs.NewInvalid("schoolId", errs.ReasonRequired))
			return
		case school == "":
			next.ServeHTTP(w, r.WithContext(reqctx.With(r.Context(), rc)))
			return
		case !sys.IsObjectIDHex(school):
			httpx.WriteError(w, r, errs.NewInvalid("schoolId", errs.ReasonInvalid))
			return
		}
		role, err := v.ActiveRole(r.Context(), rc.UserID, school)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		rc.ActiveSchoolID, rc.Role = school, role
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
