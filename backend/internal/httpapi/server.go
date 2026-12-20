// Package httpapi expõe a API da fundação: host, sessão e isolamento.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/history"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/host"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/tenant"
)

// CookieName é o cookie de sessão, preso ao host que fez o login.
const CookieName = "didax_session"

// SchoolStore lê a escola pelo id.
type SchoolStore interface {
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
}

// Server é a API HTTP.
type Server struct {
	auth   *auth.Service
	campus *campus.Service
	desk   *desk.Service
	plans       *plans.Service
	questions   *questions.Service
	assessments *assessments.Service
	corrections *corrections.Service
	materials   *materials.Service
	library     *library.Service
	calendar    *calendar.Service
	history     *history.Service
	reports     *reports.Service
	interventions *interventions.Service
	literacy    *literacy.Service
	quizzes     *quizzes.Service
	credits     *credits.Service
	guardians   *guardians.Service
	store       SchoolStore
	mux    *http.ServeMux
}

// Extra reúne serviços das fases seguintes, para o New das fases anteriores continuar igual.
type Extra struct {
	Library        *library.Service
	Calendar       *calendar.Service
	History        *history.Service
	Reports        *reports.Service
	Interventions  *interventions.Service
	Literacy       *literacy.Service
	Quizzes        *quizzes.Service
	Credits        *credits.Service
	Guardians      *guardians.Service
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// New monta o servidor.
func New(svc *auth.Service, store SchoolStore, campusSvc *campus.Service, deskSvc *desk.Service, planSvc *plans.Service, questionSvc *questions.Service, assessmentSvc *assessments.Service, correctionSvc *corrections.Service, materialSvc *materials.Service, extras ...Extra) http.Handler {
	s := &Server{auth: svc, campus: campusSvc, desk: deskSvc, plans: planSvc, questions: questionSvc, assessments: assessmentSvc, corrections: correctionSvc, materials: materialSvc, store: store, mux: http.NewServeMux()}
	if len(extras) > 0 {
		s.library = extras[0].Library
		s.calendar = extras[0].Calendar
		s.history = extras[0].History
		s.reports = extras[0].Reports
		s.interventions = extras[0].Interventions
		s.literacy = extras[0].Literacy
		s.quizzes = extras[0].Quizzes
		s.credits = extras[0].Credits
		s.guardians = extras[0].Guardians
	}
	s.mux.HandleFunc("GET /v1/healthz", s.health)
	s.mux.HandleFunc("GET /v1/host", s.host)
	s.mux.HandleFunc("POST /v1/auth/login", s.login)
	s.mux.HandleFunc("POST /v1/auth/refresh", s.refresh)
	s.mux.HandleFunc("POST /v1/auth/logout", s.logout)
	s.mux.HandleFunc("GET /v1/auth/me", s.me)
	s.mux.HandleFunc("POST /v1/auth/invites/inspect", s.inspectInvite)
	s.mux.HandleFunc("POST /v1/auth/invites/accept", s.acceptInvite)
	s.mux.HandleFunc("GET /v1/admin/schools", s.listSchools)
	s.mux.HandleFunc("POST /v1/admin/schools/{id}/select", s.selectSchool)
	s.mux.HandleFunc("GET /v1/school/context", s.schoolContext)
	s.routeCampus()
	s.routeDesk()
	s.routePlans()
	s.routeQuestions()
	s.routeAssessments()
	s.routeCorrections()
	s.routeMaterials()
	s.routePhase9()
	s.routePhase10()
	s.routePhase11()
	s.routePhase12()
	s.routePhase13()
	s.routePhase14()
	return s
}

// ServeHTTP encaminha o pedido ao mux.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) host(w http.ResponseWriter, r *http.Request) {
	parsed, sch, err := s.auth.ResolveHost(r.Context(), requestHost(r))
	if err != nil {
		writeError(w, http.StatusNotFound, "host_unknown", "Endereço não encontrado.")
		return
	}
	body := map[string]any{"kind": string(parsed.Kind), "slug": parsed.Slug}
	if sch != nil {
		body["school"] = schoolBody(*sch)
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if strings.TrimSpace(req.Login) == "" || strings.TrimSpace(req.Password) == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Informe o login e a senha.")
		return
	}
	sess, err := s.auth.Login(r.Context(), requestHost(r), req.Login, req.Password)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	setSessionCookie(w, sess.Token)
	writeJSON(w, http.StatusOK, sessionBody(sess))
}

func (s *Server) inspectInvite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	preview, err := s.auth.InspectInvite(r.Context(), requestHost(r), req.Token)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name": preview.Name, "login": preview.Login, "school_name": preview.SchoolName, "expires_at": preview.ExpiresAt.UTC(),
	})
}

func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.auth.AcceptInvite(r.Context(), requestHost(r), req.Token, req.Password); err != nil {
		writeAuthError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	sess, err := s.auth.Refresh(r.Context(), sessionToken(r), requestHost(r))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	setSessionCookie(w, sess.Token)
	writeJSON(w, http.StatusOK, sessionBody(sess))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	_ = s.auth.Logout(r.Context(), sessionToken(r))
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	me, err := s.auth.Me(r.Context(), sessionToken(r), requestHost(r))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, meBody(me))
}

func (s *Server) listSchools(w http.ResponseWriter, r *http.Request) {
	items, err := s.auth.ListSchools(r.Context(), sessionToken(r), requestHost(r))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{"id": item.ID, "slug": item.Slug, "name": item.Name})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) selectSchool(w http.ResponseWriter, r *http.Request) {
	if host.Parse(requestHost(r)).Kind != host.KindAdmin {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "Sessão inválida.")
		return
	}
	sess, err := s.auth.SelectSchool(r.Context(), sessionToken(r), r.PathValue("id"))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionBody(sess))
}

func (s *Server) schoolContext(w http.ResponseWriter, r *http.Request) {
	sess, err := s.auth.SessionOnHost(r.Context(), sessionToken(r), requestHost(r))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	tenantID, err := s.auth.RequireTenant(r.Context(), sess.Token)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	ctx := tenant.WithID(r.Context(), tenantID)
	if _, err := tenant.Require(ctx); err != nil {
		writeError(w, http.StatusForbidden, "tenant_required", "Escolha a escola.")
		return
	}
	sch, err := s.store.FindSchoolByID(ctx, tenantID)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Escola não encontrada.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tenant_id": tenantID,
		"role":      string(sess.Role),
		"kind":      string(sess.Kind),
		"school":    sch.Name,
		"modules":   sch.ModuleNames(),
	})
}

func requestHost(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); forwarded != "" {
		return forwarded
	}
	return r.Host
}

func sessionToken(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   12 * 60 * 60,
	})
}

func sessionBody(sess auth.Session) map[string]any {
	return map[string]any{
		"kind":      string(sess.Kind),
		"tenant_id": sess.TenantID,
		"role":      string(sess.Role),
		"name":      sess.Name,
		"email":     sess.Email,
	}
}

func meBody(me auth.Me) map[string]any {
	body := map[string]any{"kind": string(me.Kind), "tenant_id": me.TenantID}
	if me.User != nil {
		body["user"] = map[string]any{
			"id": me.User.ID, "name": me.User.Name, "email": me.User.Email, "role": string(me.User.Role),
		}
	}
	if me.Operator != nil {
		body["operator"] = map[string]any{"id": me.Operator.ID, "name": me.Operator.Name, "email": me.Operator.Email}
	}
	if me.School != nil {
		body["school"] = schoolBody(*me.School)
		body["modules"] = me.School.ModuleNames()
	}
	return body
}

func schoolBody(sch school.School) map[string]any {
	return map[string]any{
		"id": sch.ID, "name": sch.Name, "slug": sch.Slug, "modules": sch.ModuleNames(),
	}
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidInvite):
		writeError(w, http.StatusNotFound, "not_found", "convite inválido ou expirado")
	case errors.Is(err, auth.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "A senha precisa ter pelo menos 8 caracteres.")
	case errors.Is(err, auth.ErrSchoolSuspended):
		writeError(w, http.StatusForbidden, "school_suspended", "O acesso da sua escola está desativado no momento. Procure a escola.")
	case errors.Is(err, auth.ErrAccountDisabled):
		writeError(w, http.StatusForbidden, "account_disabled", "Sua conta está desativada. Procure a escola.")
	case errors.Is(err, auth.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, auth.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	default:
		writeError(w, http.StatusUnauthorized, "unauthenticated", "Login ou senha incorretos.")
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
