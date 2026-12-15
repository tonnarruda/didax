// Package gateway é a borda HTTP da API (SPEC-001 §4.3, RF-GW-01).
//
// Monta o roteador a partir dos módulos de serviço e aplica, nesta ordem, os
// middlewares: request id → log de acesso → recuperação de pânico →
// autenticação → exigência de platform admin no backoffice. O log fica por fora
// da recuperação para que um pânico apareça no log de acesso com status 500.
//
// O gateway não importa nenhum serviço (AR-03): os módulos chegam como Module.
package gateway

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// APIPrefix é o prefixo de toda rota (D-06).
const APIPrefix = "/api/v1/"

// HealthPath é a única rota pública (BR-11).
const HealthPath = "/api/v1/healthz"

// BackofficePrefix marca as rotas que exigem platform admin (BR-12).
const BackofficePrefix = "/api/v1/backoffice"

// Authenticator identifica o autor do request. Erro errs.Unauthenticated vira 401;
// qualquer outro erro vira a resposta correspondente do envelope (§4.1).
type Authenticator interface {
	Authenticate(r *http.Request) (reqctx.RequestContext, error)
}

// MembershipVerifier confere o vínculo ativo do usuário com a escola (SPEC-002 BR-26).
// errs.Forbidden quando não há vínculo ACTIVE.
type MembershipVerifier interface {
	ActiveRole(ctx context.Context, userID, schoolID string) (reqctx.Role, error)
}

// HealthCheck responde se as dependências da API estão de pé.
type HealthCheck func(ctx context.Context) error

// Module é um serviço que registra suas rotas no gateway.
type Module interface {
	Mount(r *Router)
}

// Config parametriza o gateway. Campos zerados recebem os padrões.
type Config struct {
	Auth Authenticator
	// Memberships confere a escola ativa (X-School-Id). nil = modo dev: a escola e o
	// papel vêm do próprio Authenticator (X-Dev-School-Id/X-Dev-Role, BR-30).
	Memberships   MembershipVerifier
	Health        HealthCheck
	HealthTimeout time.Duration // padrão 2s (§5.4)
	IDGen         sys.IDGen     // gera request ids; padrão ObjectIDGen
}

// Gateway é o http.Handler da API.
type Gateway struct {
	handler http.Handler
	router  *Router
}

// New monta o gateway. Entra em pânico se a composição for inválida (sem
// Authenticator, rota mal formada, rota repetida): é erro de boot.
func New(cfg Config, modules ...Module) *Gateway {
	if cfg.Auth == nil {
		panic("gateway: Config.Auth é obrigatório")
	}
	if cfg.HealthTimeout <= 0 {
		cfg.HealthTimeout = 2 * time.Second
	}
	if cfg.IDGen == nil {
		cfg.IDGen = sys.ObjectIDGen{}
	}

	router := newRouter()
	router.HandlePublic("GET "+HealthPath, healthHandler(cfg.Health, cfg.HealthTimeout))
	for _, m := range modules {
		m.Mount(router)
	}
	router.mux.HandleFunc("/", router.fallback)

	var h http.Handler = router.mux
	h = requirePlatformAdmin(h)
	h = activeSchool(cfg.Memberships, router, h)
	h = authenticate(cfg.Auth, router, h)
	h = recoverPanics(h)
	h = accessLog(h)
	h = tagRoute(router, h)
	h = requestID(cfg.IDGen, h)
	return &Gateway{handler: h, router: router}
}

// ServeHTTP implementa http.Handler.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.handler.ServeHTTP(w, r)
}

// Routes devolve os padrões registrados ("GET /api/v1/..."), ordenados.
func (g *Gateway) Routes() []string {
	out := append([]string(nil), g.router.patterns...)
	sort.Strings(out)
	return out
}

// PublicRoutes devolve os padrões que dispensam autenticação (SPEC-002 BR-25), ordenados.
func (g *Gateway) PublicRoutes() []string {
	var out []string
	for p := range g.router.public {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func healthHandler(check HealthCheck, timeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			if err := check(ctx); err != nil {
				httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
				return
			}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// Router registra as rotas dos módulos e guarda a lista para inspeção (AC-15).
type Router struct {
	mux      *http.ServeMux
	patterns []string
	public   map[string]bool
}

func newRouter() *Router { return &Router{mux: http.NewServeMux(), public: map[string]bool{}} }

// HandlePublic registra uma rota que dispensa autenticação (BR-25). Se o request
// trouxer credencial válida, o usuário é identificado; se não, segue anônimo.
func (rt *Router) HandlePublic(pattern string, h http.HandlerFunc) {
	rt.Handle(pattern, h)
	rt.public[pattern] = true
}

// isPublic diz se o request casa com uma rota pública.
func (rt *Router) isPublic(r *http.Request) bool {
	_, pattern := rt.mux.Handler(r)
	return rt.public[pattern]
}

var methods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

// Handle registra h. O padrão precisa ser "MÉTODO /api/v1/..."; fora disso, pânico.
func (rt *Router) Handle(pattern string, h http.Handler) {
	method, path, ok := strings.Cut(pattern, " ")
	if !ok || !isMethod(method) || !strings.HasPrefix(path, APIPrefix) {
		panic("gateway: padrão de rota inválido (quero \"MÉTODO /api/v1/...\"): " + pattern)
	}
	rt.mux.Handle(pattern, h)
	rt.patterns = append(rt.patterns, pattern)
}

// HandleFunc registra f.
func (rt *Router) HandleFunc(pattern string, f http.HandlerFunc) { rt.Handle(pattern, f) }

func isMethod(m string) bool {
	for _, x := range methods {
		if m == x {
			return true
		}
	}
	return false
}

// fallback responde rota inexistente (404) e método não suportado (405) no envelope §4.1.
func (rt *Router) fallback(w http.ResponseWriter, r *http.Request) {
	var allowed []string
	for _, m := range methods {
		probe := r.Clone(r.Context())
		probe.Method = m
		if _, pattern := rt.mux.Handler(probe); pattern != "/" && pattern != "" {
			allowed = append(allowed, m)
		}
	}
	if len(allowed) == 0 {
		httpx.WriteError(w, r, errs.NewNotFound("rota não encontrada"))
		return
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	httpx.WriteJSON(w, http.StatusMethodNotAllowed, httpx.ErrorBody{Error: httpx.ErrorPayload{
		Code:    "METHOD_NOT_ALLOWED",
		Message: "método não suportado nesta rota",
	}})
}
