// Package httpapi expõe o identity por HTTP (SPEC-002 §6, T-10).
//
// Os handlers só traduzem HTTP ↔ caso de uso. Autenticação, escola ativa e a
// exigência de platform admin no backoffice são do gateway (BR-24..BR-28). As rotas
// públicas (BR-25) são registradas com HandlePublic.
package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/identity/internal/app"
	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/store"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Cookie de refresh (BR-33).
const (
	RefreshCookie = "didax_refresh"
	cookiePath    = "/api/v1/auth"
)

// Options parametriza os handlers.
type Options struct {
	SecureCookie bool // ENV=production
}

// Handlers são os handlers do identity.
type Handlers struct {
	svc  *app.Service
	opts Options
}

// New cria os handlers.
func New(svc *app.Service, opts Options) *Handlers { return &Handlers{svc: svc, opts: opts} }

// Mount registra as rotas.
func (h *Handlers) Mount(r *gateway.Router) {
	// Públicas (BR-25).
	r.HandlePublic("POST /api/v1/auth/login", h.login)
	r.HandlePublic("POST /api/v1/auth/refresh", h.refresh)
	r.HandlePublic("POST /api/v1/auth/logout", h.logout)
	r.HandlePublic("GET /api/v1/auth/invites/{token}", h.previewInvite)
	r.HandlePublic("POST /api/v1/auth/invites/{token}/accept", h.acceptInvite)
	// Autenticadas.
	r.HandleFunc("GET /api/v1/auth/me", h.me)
	r.HandleFunc("POST /api/v1/auth/select-school", h.selectSchool)
	r.HandleFunc("POST /api/v1/auth/password", h.changePassword)
	// Escola ativa (X-School-Id).
	r.HandleFunc("GET /api/v1/schools/current/members", h.schoolScope(h.listMembers))
	r.HandleFunc("PATCH /api/v1/schools/current/members/{userId}", h.schoolScope(h.changeMember))
	r.HandleFunc("POST /api/v1/schools/current/invites", h.schoolScope(h.invite))
	r.HandleFunc("GET /api/v1/schools/current/invites", h.schoolScope(h.listInvites))
	r.HandleFunc("DELETE /api/v1/schools/current/invites/{inviteId}", h.schoolScope(h.revokeInvite))
	// Backoffice (platform admin, BR-12).
	r.HandleFunc("GET /api/v1/backoffice/schools/{schoolId}/members", h.backofficeScope(h.listMembers))
	r.HandleFunc("PATCH /api/v1/backoffice/schools/{schoolId}/members/{userId}", h.backofficeScope(h.changeMember))
	r.HandleFunc("POST /api/v1/backoffice/schools/{schoolId}/invites", h.backofficeScope(h.invite))
	r.HandleFunc("GET /api/v1/backoffice/schools/{schoolId}/invites", h.backofficeScope(h.listInvites))
	r.HandleFunc("DELETE /api/v1/backoffice/schools/{schoolId}/invites/{inviteId}", h.backofficeScope(h.revokeInvite))
}

// --- JSON --------------------------------------------------------------------------------

// UserJSON são os dados públicos do usuário.
type UserJSON struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Email           string `json:"email"`
	Username        string `json:"username"`
	IsPlatformAdmin bool   `json:"isPlatformAdmin"`
}

// MembershipJSON é um vínculo ativo na resposta de login e do me.
type MembershipJSON struct {
	SchoolID string `json:"schoolId"`
	Role     string `json:"role"`
}

// SessionJSON é a resposta de login, refresh e aceite com senha nova (FR-11).
type SessionJSON struct {
	Token       string           `json:"token"`
	ExpiresIn   int64            `json:"expiresIn"`
	User        UserJSON         `json:"user"`
	Memberships []MembershipJSON `json:"memberships"`
}

// MemberJSON é um vínculo na lista de membros.
type MemberJSON struct {
	UserID      string     `json:"userId"`
	Name        string     `json:"name,omitempty"`
	Email       string     `json:"email,omitempty"`
	Username    string     `json:"username,omitempty"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	InvitedAt   *time.Time `json:"invitedAt,omitempty"`
	ActivatedAt *time.Time `json:"activatedAt,omitempty"`
	SuspendedAt *time.Time `json:"suspendedAt,omitempty"`
}

// InviteJSON é um convite pendente.
type InviteJSON struct {
	InviteID  string    `json:"inviteId"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type list[T any] struct {
	Items []T `json:"items"`
}

func userJSON(u domain.User) UserJSON {
	return UserJSON{ID: u.ID, Name: u.Name, Email: u.Email, Username: u.Username, IsPlatformAdmin: u.IsPlatformAdmin}
}

func membershipsJSON(ms []domain.Membership) []MembershipJSON {
	out := make([]MembershipJSON, len(ms))
	for i, m := range ms {
		out[i] = MembershipJSON{SchoolID: m.SchoolID, Role: string(m.Role)}
	}
	return out
}

func optTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func memberJSON(m domain.Membership, name, email, username string) MemberJSON {
	return MemberJSON{
		UserID: m.UserID, Name: name, Email: email, Username: username, Role: string(m.Role), Status: string(m.Status),
		InvitedAt: optTime(m.InvitedAt), ActivatedAt: optTime(m.ActivatedAt), SuspendedAt: optTime(m.SuspendedAt),
	}
}

// --- sessão ------------------------------------------------------------------------------

type loginBody struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) {
	var b loginBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	auth, err := h.svc.Login(r.Context(), app.LoginInput{Login: b.Login, Password: b.Password, UserAgent: r.UserAgent()})
	h.writeSession(w, r, auth, err)
}

func (h *Handlers) refresh(w http.ResponseWriter, r *http.Request) {
	auth, err := h.svc.Refresh(r.Context(), refreshFrom(r), r.UserAgent())
	if err != nil {
		h.clearCookie(w) // cookie que não vale mais só atrapalha o cliente
	}
	h.writeSession(w, r, auth, err)
}

func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Logout(r.Context(), refreshFrom(r)); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) writeSession(w http.ResponseWriter, r *http.Request, auth app.Auth, err error) {
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.setCookie(w, auth.RefreshToken, auth.RefreshExpiresAt)
	httpx.WriteJSON(w, http.StatusOK, SessionJSON{
		// A validade configurada, não o tempo restante: o iat é truncado no segundo e o
		// tempo restante oscilaria entre 899 e 900.
		Token: auth.AccessToken, ExpiresIn: int64(auth.AccessTTL.Seconds()),
		User: userJSON(auth.User), Memberships: membershipsJSON(auth.Memberships),
	})
}

func refreshFrom(r *http.Request) string {
	if c, err := r.Cookie(RefreshCookie); err == nil {
		return c.Value
	}
	return ""
}

// setCookie grava o refresh token (BR-33).
func (h *Handlers) setCookie(w http.ResponseWriter, raw string, expires time.Time) {
	maxAge := int(time.Until(expires).Seconds())
	http.SetCookie(w, &http.Cookie{
		Name: RefreshCookie, Value: raw, Path: cookiePath, MaxAge: maxAge,
		HttpOnly: true, Secure: h.opts.SecureCookie, SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handlers) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: RefreshCookie, Value: "", Path: cookiePath, MaxAge: -1,
		HttpOnly: true, Secure: h.opts.SecureCookie, SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) {
	rc, _ := reqctx.From(r.Context())
	u, ms, err := h.svc.Me(r.Context(), rc.UserID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": userJSON(u), "memberships": membershipsJSON(ms)})
}

type selectSchoolBody struct {
	SchoolID string `json:"schoolId"`
}

func (h *Handlers) selectSchool(w http.ResponseWriter, r *http.Request) {
	var b selectSchoolBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rc, _ := reqctx.From(r.Context())
	role, err := h.svc.SelectSchool(r.Context(), rc.UserID, b.SchoolID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"schoolId": b.SchoolID, "role": string(role)})
}

type passwordBody struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (h *Handlers) changePassword(w http.ResponseWriter, r *http.Request) {
	var b passwordBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rc, _ := reqctx.From(r.Context())
	err := h.svc.ChangePassword(r.Context(), app.ChangePasswordInput{
		UserID: rc.UserID, CurrentPassword: b.CurrentPassword, NewPassword: b.NewPassword, RefreshToken: refreshFrom(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- convite público ----------------------------------------------------------------------

func (h *Handlers) previewInvite(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.PreviewInvite(r.Context(), r.PathValue("token"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"schoolId": p.SchoolID, "role": p.Role, "email": p.Email, "username": p.Username, "name": p.Name,
		"needsPassword": p.NeedsPassword, "expiresAt": p.ExpiresAt,
	})
}

type acceptBody struct {
	Password string `json:"password"`
	Name     string `json:"name"`
}

func (h *Handlers) acceptInvite(w http.ResponseWriter, r *http.Request) {
	var b acceptBody
	if r.ContentLength != 0 {
		if err := httpx.DecodeJSON(r, &b); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	rc, _ := reqctx.From(r.Context())
	res, err := h.svc.AcceptInvite(r.Context(), app.AcceptInput{
		Token: r.PathValue("token"), Password: b.Password, Name: b.Name, ActorUserID: rc.UserID, UserAgent: r.UserAgent(),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if res.Auth != nil {
		h.writeSession(w, r, *res.Auth, nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"membership": map[string]string{"schoolId": res.Membership.SchoolID, "role": string(res.Membership.Role), "status": string(res.Membership.Status)},
	})
}

// --- membros e convites --------------------------------------------------------------------

// scoped recebe o ator e a escola já resolvidos.
type scoped func(w http.ResponseWriter, r *http.Request, actor domain.Actor, schoolID string)

// schoolScope: escola do X-School-Id e papel do vínculo, conferidos pelo gateway. O
// platform admin não usa a flag aqui (BR-28): vale o papel do vínculo.
func (h *Handlers) schoolScope(next scoped) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rc, _ := reqctx.From(r.Context())
		next(w, r, domain.Actor{UserID: rc.UserID, Role: rc.Role}, rc.ActiveSchoolID)
	}
}

// backofficeScope: escola do caminho, ator platform admin (o gateway já exigiu, BR-12).
func (h *Handlers) backofficeScope(next scoped) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rc, _ := reqctx.From(r.Context())
		next(w, r, domain.Actor{UserID: rc.UserID, IsPlatformAdmin: true}, r.PathValue("schoolId"))
	}
}

func (h *Handlers) listMembers(w http.ResponseWriter, r *http.Request, actor domain.Actor, schoolID string) {
	q := r.URL.Query()
	views, err := h.svc.ListMembers(r.Context(), actor, schoolID, store.MemberFilter{
		Role: reqctx.Role(q.Get("role")), Status: domain.Status(q.Get("status")),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := list[MemberJSON]{Items: make([]MemberJSON, len(views))}
	for i, v := range views {
		out.Items[i] = memberJSON(v.Membership, v.Name, v.Email, v.Username)
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

type inviteBody struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

func (h *Handlers) invite(w http.ResponseWriter, r *http.Request, actor domain.Actor, schoolID string) {
	var b inviteBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := h.svc.Invite(r.Context(), app.InviteInput{Actor: actor, SchoolID: schoolID, Email: b.Email, Name: b.Name, Role: reqctx.Role(b.Role)})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"inviteId": res.InviteID, "link": res.Link, "expiresAt": res.ExpiresAt,
		"member": memberJSON(res.Membership, res.User.Name, res.User.Email, res.User.Username),
	})
}

func (h *Handlers) listInvites(w http.ResponseWriter, r *http.Request, actor domain.Actor, schoolID string) {
	views, err := h.svc.ListInvites(r.Context(), actor, schoolID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := list[InviteJSON]{Items: make([]InviteJSON, len(views))}
	for i, v := range views {
		out.Items[i] = InviteJSON{InviteID: v.ID, Email: v.Email, Name: v.Name, Username: v.Username, Role: string(v.Role), CreatedAt: v.CreatedAt, ExpiresAt: v.ExpiresAt}
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) revokeInvite(w http.ResponseWriter, r *http.Request, actor domain.Actor, schoolID string) {
	if err := h.svc.RevokeInvite(r.Context(), actor, schoolID, r.PathValue("inviteId")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type changeBody struct {
	Role   *string `json:"role"`
	Status *string `json:"status"`
}

func (h *Handlers) changeMember(w http.ResponseWriter, r *http.Request, actor domain.Actor, schoolID string) {
	var b changeBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var ch domain.MemberChange
	if b.Role != nil {
		role := reqctx.Role(*b.Role)
		ch.Role = &role
	}
	if b.Status != nil {
		st := domain.Status(*b.Status)
		ch.Status = &st
	}
	m, err := h.svc.ChangeMember(r.Context(), actor, schoolID, r.PathValue("userId"), ch)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, memberJSON(m, "", "", ""))
}
