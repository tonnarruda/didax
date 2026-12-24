package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

const refreshCookieName = "didax_refresh"

// loginRequest aceita login (e-mail ou usuário) e, por compatibilidade, email (LG-01).
type loginRequest struct {
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type sessionUserResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email,omitempty"`
	Username string `json:"username,omitempty"`
	Name     string `json:"name"`
	// DisplayName é o nome escolhido nas configurações (ou o cadastrado).
	DisplayName string   `json:"display_name,omitempty"`
	Role        string   `json:"role"`
	TenantID    string   `json:"tenant_id"`
	ClassIDs    []string `json:"class_ids,omitempty"`
	// Scoped diz que a coordenação tem turmas atribuídas (F1-01b): ela vê
	// só elas, e não a escola toda.
	Scoped bool `json:"scoped,omitempty"`
	// Modules são os módulos ligados na escola (SPEC-022 MD-30). Sempre
	// explícita: escola anterior à SPEC-022 devolve os quatro; Essencial, [].
	Modules []string `json:"modules"`
	// Features são as feature flags que valem para a escola (SPEC-023 D-07):
	// "literacy_writing" quando a Produção Textual está liberada. Sempre
	// explícita; sem escola conhecida, vazia (fail-closed).
	Features []string `json:"features"`
	// SchoolURL é o endereço da escola: quem entrou pelo de outra é levado
	// para ele. Vazio sem SCHOOL_URL_TEMPLATE.
	SchoolURL string `json:"school_url,omitempty"`
}

type sessionResponse struct {
	TokenType   string              `json:"token_type"`
	AccessToken string              `json:"access_token"`
	ExpiresIn   int64               `json:"expires_in"`
	User        sessionUserResponse `json:"user"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if s.identity == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de identidade não configurado", nil))
		return
	}
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// Chave pelo mesmo identificador que o login usa (login tem precedência
	// sobre email, LG-01): quem entra por usuário também tem limite (Fase 5).
	key := strings.ToLower(strings.TrimSpace(req.Login))
	if key == "" {
		key = strings.ToLower(strings.TrimSpace(req.Email))
	}
	if s.loginLimiter.Exceeded(key) {
		s.writeError(w, r, errLoginRateLimited())
		return
	}
	sess, err := s.identity.Login(r.Context(), appidentity.Credentials{
		Login: req.Login, Email: req.Email, Password: req.Password,
	})
	if err != nil {
		if key != "" {
			s.loginLimiter.Record(key)
		}
		s.writeError(w, r, err)
		return
	}
	s.writeSession(w, r, sess)
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	if s.identity == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de identidade não configurado", nil))
		return
	}
	token := refreshFromRequest(r)
	if token == "" {
		s.writeError(w, r, errUnauthenticated("refresh token ausente"))
		return
	}
	sess, err := s.identity.Refresh(r.Context(), token)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.writeSession(w, r, sess)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if s.identity == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de identidade não configurado", nil))
		return
	}
	token := refreshFromRequest(r)
	jti, _ := extractJTI(bearerToken(r))
	if err := s.identity.Logout(r.Context(), token, jti); err != nil {
		s.writeError(w, r, err)
		return
	}
	clearRefreshCookie(w, s.hsts)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	writeJSON(w, http.StatusOK, sessionUserResponse{
		ID: actor.UserID, Name: actor.Name, Role: string(actor.Role),
		TenantID: actor.TenantID, ClassIDs: actor.ClassIDs, Scoped: actor.Scope != nil,
		Modules: s.sessionModules(r, actor.TenantID), Features: s.sessionFeatures(r, actor.TenantID),
		SchoolURL: s.schoolURL(r.Context(), actor.TenantID),
	})
}

// coordinatorScoped diz se a coordenação tem turmas atribuídas. Falha na
// leitura vale "não": é só o texto da tela; o recorte de verdade é aplicado
// a cada pedido.
func (s *Server) coordinatorScoped(r *http.Request, role lessonplan.Role, tenantID, userID string) bool {
	if role != lessonplan.RoleCoordinator || s.classes == nil {
		return false
	}
	scope, err := s.classes.CoordinatorScope(r.Context(), tenantID, userID)
	return err == nil && scope != nil
}

// sessionModules lista os módulos ligados para o front esconder o que não é
// do plano. Falha na leitura devolve todos: é só a tela; o bloqueio de
// verdade é o do backend (MD-10).
// sessionSchool é a escola da sessão: a do contexto (rota autenticada) ou a
// do gate (login e refresh). ok falso sem gate ou se a leitura falhar.
func (s *Server) sessionSchool(r *http.Request, tenantID string) (*school.School, bool) {
	sc, ok := schoolFrom(r.Context())
	if !ok && s.schoolGate != nil && tenantID != "" {
		if found, err := s.schoolGate.School(r.Context(), tenantID); err == nil {
			sc, ok = found, true
		}
	}
	return sc, ok
}

// FeatureLiteracyWriting é a flag da Produção Textual na sessão (SPEC-023 D-07).
const FeatureLiteracyWriting = "literacy_writing"

// sessionFeatures lista as feature flags que valem para a escola. Sem escola
// conhecida, nenhuma: flag nova nasce desligada.
func (s *Server) sessionFeatures(r *http.Request, tenantID string) []string {
	out := []string{}
	if sc, ok := s.sessionSchool(r, tenantID); ok && sc.LiteracyWritingOn() {
		out = append(out, FeatureLiteracyWriting)
	}
	return out
}

func (s *Server) sessionModules(r *http.Request, tenantID string) []string {
	sc, ok := s.sessionSchool(r, tenantID)
	mods := school.AllModules()
	if ok {
		mods = sc.EnabledModules()
	}
	out := make([]string, len(mods))
	for i, m := range mods {
		out[i] = string(m)
	}
	return out
}

func (s *Server) writeSession(w http.ResponseWriter, r *http.Request, sess *appidentity.Session) {
	setRefreshCookie(w, sess.RefreshToken, s.hsts)
	writeJSON(w, http.StatusOK, s.toSessionResponse(r, sess))
}

func (s *Server) toSessionResponse(r *http.Request, sess *appidentity.Session) sessionResponse {
	return sessionResponse{
		TokenType:   "Bearer",
		AccessToken: sess.AccessToken,
		ExpiresIn:   sess.ExpiresIn,
		User: sessionUserResponse{
			ID: sess.User.ID, Email: sess.User.Email, Username: sess.User.Username, Name: sess.User.Name,
			DisplayName: sess.DisplayName,
			Role:        string(sess.User.Role), TenantID: sess.User.TenantID, ClassIDs: sess.User.ClassIDs,
			Scoped:    s.coordinatorScoped(r, sess.User.Role, sess.User.TenantID, sess.User.ID),
			Modules:   s.sessionModules(r, sess.User.TenantID),
			Features:  s.sessionFeatures(r, sess.User.TenantID),
			SchoolURL: s.schoolURL(r.Context(), sess.User.TenantID),
		},
	}
}

func refreshFromRequest(r *http.Request) string {
	if c, err := r.Cookie(refreshCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	if r.Body == nil || r.ContentLength == 0 {
		return ""
	}
	var req refreshRequest
	if err := decodeJSON(r, &req); err != nil {
		return ""
	}
	return strings.TrimSpace(req.RefreshToken)
}

// setRefreshCookie grava o refresh (7 dias). secure segue o HSTS, que só liga
// em produção: lá o cookie não trafega por HTTP puro (B1); local, sem TLS,
// continua funcionando.
func setRefreshCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     "/v1/auth",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(appidentity.RefreshTTLDefault.Seconds()),
	})
}

func clearRefreshCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/v1/auth",
		HttpOnly: true,
		Secure:   secure,
		MaxAge:   -1,
	})
}

func extractJTI(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return "", errUnauthenticated("token malformado")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var c struct {
		JTI string `json:"jti"`
	}
	if err := json.Unmarshal(payload, &c); err != nil {
		return "", err
	}
	return c.JTI, nil
}
