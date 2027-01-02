package httpapi

import (
	"context"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Rotas do backoffice (SPEC-016). Ficam fora do middleware do app: o token é
// de operador, com audiência própria, e nenhum token de escola entra aqui.

const (
	operatorLoginRate   = 10
	backofficeInviteTTL = domainid.InviteTTLDefault
)

type operatorCtxKey struct{}

type operatorLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type operatorResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	// Role e Permissions dizem à tela o que mostrar. O controle de verdade é
	// operatorCan, aqui no backend (DIDAX-BACKOFFICE-001 §3.7).
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

func toOperatorResponse(ref backoffice.OperatorRef) operatorResponse {
	perms := ref.Role.Permissions()
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		out = append(out, string(p))
	}
	return operatorResponse{ID: ref.ID, Email: ref.Email, Name: ref.Name, Role: string(ref.Role), Permissions: out}
}

type operatorSessionResponse struct {
	AccessToken string           `json:"access_token"`
	ExpiresAt   time.Time        `json:"expires_at"`
	Operator    operatorResponse `json:"operator"`
}

type addressJSON struct {
	CEP        string `json:"cep"`
	Street     string `json:"street"`
	Number     string `json:"number"`
	Complement string `json:"complement"`
	District   string `json:"district"`
	City       string `json:"city"`
	UF         string `json:"uf"`
}

type contactJSON struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type schoolResponse struct {
	ID string `json:"id"`
	// URL é o endereço da escola no app; vazio sem SCHOOL_URL_TEMPLATE.
	URL       string      `json:"url,omitempty"`
	Name      string      `json:"name"`
	LegalName string      `json:"legal_name"`
	CNPJ      string      `json:"cnpj"`
	Address   addressJSON `json:"address"`
	Contact   contactJSON `json:"contact"`
	Status    string      `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
	Users     int         `json:"users"`
	Pending   int         `json:"pending"`
	Active    int         `json:"active"`
	Disabled  int         `json:"disabled"`
	Students  int         `json:"students"`
	Classes   int         `json:"classes"`
	// Modules são os módulos ligados, sempre explícitos (SPEC-022 MD-44).
	Modules []string `json:"modules"`
	// Professores que ocupam vaga e o limite do plano; 0 = sem limite (LP-05).
	TeachersActive  int `json:"teachers_active"`
	TeachersPending int `json:"teachers_pending"`
	TeacherLimit    int `json:"teacher_limit"`
	// SPEC-024: etapa do onboarding (ON-02), situação financeira (CT-06) e
	// resumo do contrato; contract nil sem contrato.
	Onboarding  string               `json:"onboarding"`
	StalledDays int                  `json:"stalled_days"`
	Finance     string               `json:"finance"`
	Contract    *schoolContractBrief `json:"contract"`
	// Organização vigente (RF-003).
	OrganizationID   string `json:"organization_id"`
	OrganizationName string `json:"organization_name"`
}

type schoolContractBrief struct {
	EndsOn       string `json:"ends_on"`
	Expired      bool   `json:"expired"`
	Expiring     bool   `json:"expiring"`
	MonthlyCents int64  `json:"monthly_cents"`
	OverdueCents int64  `json:"overdue_cents"`
}

type schoolProfileRequest struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	LegalName string      `json:"legal_name"`
	CNPJ      string      `json:"cnpj"`
	Address   addressJSON `json:"address"`
	Contact   contactJSON `json:"contact"`
	// Package é o pacote de módulos da escola nova (MD-05); vazio = Essencial.
	Package string `json:"package,omitempty"`
	// Fluency soma o Letramento (módulo fluencia), vendido à parte, ao nível (MD-03).
	Fluency bool `json:"fluency,omitempty"`
	// Modules são os recursos da escola nova (DIDAX-COM-004); com eles,
	// Package e Fluency são ignorados.
	Modules []school.Module `json:"modules,omitempty"`
	// OrganizationID vincula a escola nova; vazio cria uma organização com o
	// nome da escola (RF-003).
	OrganizationID string `json:"organization_id,omitempty"`
}

// modules resolve os recursos da escola nova: a lista, ou o nível antigo
// (vazio = Core) mais o Letramento. Nível desconhecido (inclusive os da
// escada antiga, como engajamento) é 422.
func (r schoolProfileRequest) modules() ([]school.Module, error) {
	if len(r.Modules) > 0 {
		return r.Modules, nil
	}
	pkg := r.Package
	if pkg == "" {
		pkg = school.PackageCore
	}
	if _, ok := school.PackageModules(pkg); !ok {
		return nil, lessonplan.Invalid("nível de módulos desconhecido: "+pkg, lessonplan.FieldError{Field: "package", Reason: "invalid"})
	}
	var addons []string
	if r.Fluency {
		addons = []string{"fluencia"}
	}
	return school.ModulesOf(nil, pkg, addons), nil
}

func (r schoolProfileRequest) profile() school.Profile {
	a, c := r.Address, r.Contact
	return school.Profile{
		Name: r.Name, LegalName: r.LegalName, CNPJ: r.CNPJ,
		Address: school.Address{CEP: a.CEP, Street: a.Street, Number: a.Number, Complement: a.Complement, District: a.District, City: a.City, UF: a.UF},
		Contact: school.Contact{Name: c.Name, Email: c.Email, Phone: c.Phone},
	}
}

type userViewResponse struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Role      string              `json:"role"`
	Login     string              `json:"login"`
	Email     string              `json:"email,omitempty"`
	Username  string              `json:"username,omitempty"`
	Status    string              `json:"status"`
	Classes   []userClassResponse `json:"classes"`
	CreatedAt time.Time           `json:"created_at"`
}

type userClassResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Subject string `json:"subject,omitempty"`
}

type classViewResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Grade     string `json:"grade,omitempty"`
	Subject   string `json:"subject,omitempty"`
	OwnerName string `json:"owner_name"`
	Students  int    `json:"students"`
}

type inviteLinkResponse struct {
	Login     string    `json:"login"`
	Username  string    `json:"username,omitempty"`
	Name      string    `json:"name"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
}

type auditResponse struct {
	At            time.Time `json:"at"`
	OperatorEmail string    `json:"operator_email"`
	Action        string    `json:"action"`
	SchoolID      string    `json:"school_id,omitempty"`
	Target        string    `json:"target,omitempty"`
	Detail        string    `json:"detail,omitempty"`
	Origin        string    `json:"origin,omitempty"`
	Result        string    `json:"result"`
}

// SetAppBaseURL define a URL pública do app usada nos links de convite.
func (s *Server) SetAppBaseURL(raw string) *Server {
	s.appBaseURL = strings.TrimRight(strings.TrimSpace(raw), "/")
	return s
}

func (s *Server) registerBackoffice(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/backoffice/auth/login", s.noStore(s.limitOperatorLogin(s.operatorLogin)))
	mux.HandleFunc("POST /v1/backoffice/auth/logout", s.operatorOnly(s.operatorLogout))
	mux.HandleFunc("POST /v1/backoffice/auth/refresh", s.noStore(s.operatorRefresh))
	mux.HandleFunc("GET /v1/backoffice/auth/me", s.operatorOnly(s.operatorMe))
	s.registerBackofficeAdmin(mux)
	s.registerBackofficeAICatalog(mux)
	s.registerBackofficeFX(mux)
	s.registerBackofficeSkillLinks(mux)
	s.registerBackofficeAIConfig(mux)
	mux.HandleFunc("GET /v1/backoffice/dashboard", s.operatorCan(operator.PermDashboard, s.boDashboard))
	mux.HandleFunc("GET /v1/backoffice/ai-quality", s.operatorCan(operator.PermMonitoringRead, s.boAIQuality))
	// A lista de escolas serve também ao comercial e ao financeiro (aplicar
	// proposta, filtros de custo); cadastrar e editar seguem só em operação.
	mux.HandleFunc("GET /v1/backoffice/schools", s.operatorCan(operator.PermOrgsRead, s.boListSchools))
	mux.HandleFunc("POST /v1/backoffice/schools", s.operatorCan(operator.PermOrgsWrite, s.boCreateSchool))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}", s.operatorCan(operator.PermOrgsRead, s.boGetSchool))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}", s.operatorCan(operator.PermOrgsWrite, s.boUpdateSchool))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/suspend", s.operatorCan(operator.PermOrgsWrite, s.boSchoolStatus(school.StatusSuspended)))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/activate", s.operatorCan(operator.PermOrgsWrite, s.boSchoolStatus(school.StatusActive)))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/users", s.operatorCan(operator.PermUsersRead, s.boSchoolUsers))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/users", s.operatorCan(operator.PermUsersWrite, s.boAddUser))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/classes", s.operatorCan(operator.PermOrgsRead, s.boSchoolClasses))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/history", s.operatorCan(operator.PermOrgsRead, s.boSchoolHistory))
	mux.HandleFunc("POST /v1/backoffice/users/{id}/invite", s.operatorCan(operator.PermUsersWrite, s.boInvite))
	mux.HandleFunc("POST /v1/backoffice/users/{id}/disable", s.operatorCan(operator.PermUsersWrite, s.boUserStatus(domainid.StatusDisabled)))
	mux.HandleFunc("POST /v1/backoffice/users/{id}/enable", s.operatorCan(operator.PermUsersWrite, s.boUserStatus(domainid.StatusActive)))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/view-as", s.operatorOnly(s.boViewAs))
	mux.HandleFunc("GET /v1/backoffice/audit", s.operatorCan(operator.PermAuditRead, s.boAudit))
	s.registerBackofficeAIProvider(mux)
	s.registerBackofficeAIBudget(mux)
	s.registerBackofficeModules(mux)
	s.registerBackofficeFairUse(mux)
	s.registerBackofficeProposals(mux)
	s.registerBackofficeContracts(mux)
	s.registerBackofficeMonetization(mux)
	s.registerBackofficeLetramento(mux)
	s.registerBackofficeOps(mux)
	s.registerBackofficeOrgs(mux)
	s.registerBackofficeCommercial2(mux)
	s.registerBackofficeV2(mux)
}

// noStore impede cache de respostas com credenciais (tokens, links de convite).
func (s *Server) noStore(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	}
}

func (s *Server) limitOperatorLogin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.operatorLoginLimiter.Allow("op\x00" + s.clientIP(r)) {
			s.writeError(w, r, errRateLimited())
			return
		}
		h(w, r)
	}
}

type operatorSession struct {
	ref backoffice.OperatorRef
	jti string
}

// operatorOnly verifica o token de operador (BO-03) e põe o operador no
// contexto, de onde a auditoria o lê (BO-06).
func (s *Server) operatorOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.noStore(func(w http.ResponseWriter, r *http.Request) {
		if s.backoffice == nil {
			s.writeError(w, r, lessonplan.NotFound("backoffice desativado"))
			return
		}
		token := bearerToken(r)
		if token == "" {
			s.writeError(w, r, errUnauthenticated("sessão de operador ausente"))
			return
		}
		vctx, cancel := context.WithTimeout(r.Context(), sessionCheckTimeout)
		ref, jti, err := s.backoffice.VerifyOperator(vctx, token)
		cancel()
		if backoffice.IsOperatorUnauthorized(err) {
			s.writeError(w, r, errUnauthenticated("sessão de operador inválida"))
			return
		}
		if err != nil {
			// Banco fora: 503, sem deslogar o operador. A tela de saúde do
			// sistema precisa funcionar justamente nessa hora.
			s.writeError(w, r, errUnavailable("o banco de dados não respondeu; a API está no ar"))
			return
		}
		ctx := backoffice.WithOperator(r.Context(), ref)
		ctx = backoffice.WithOrigin(ctx, s.clientIP(r))
		ctx = context.WithValue(ctx, operatorCtxKey{}, operatorSession{ref: ref, jti: jti})
		h(w, r.WithContext(ctx))
	})
}

// operatorCan é operatorOnly mais a permissão do perfil (§3.7). Ocultar o
// menu na tela não basta: sem a permissão, a rota responde 403 e a tentativa
// vai para a auditoria (§6, §9 fluxo 9).
func (s *Server) operatorCan(p operator.Permission, h http.HandlerFunc) http.HandlerFunc {
	return s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		ref := operatorFrom(r.Context()).ref
		if !ref.Can(p) {
			s.backoffice.RecordDenied(r.Context(), r.Method+" "+r.URL.Path)
			s.writeError(w, r, lessonplan.Forbidden("seu perfil não tem acesso a esta área"))
			return
		}
		h(w, r)
	})
}

// operatorCanAny é operatorCan para rota que atende a mais de uma área.
func (s *Server) operatorCanAny(perms []operator.Permission, h http.HandlerFunc) http.HandlerFunc {
	return s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		ref := operatorFrom(r.Context()).ref
		for _, p := range perms {
			if ref.Can(p) {
				h(w, r)
				return
			}
		}
		s.backoffice.RecordDenied(r.Context(), r.Method+" "+r.URL.Path)
		s.writeError(w, r, lessonplan.Forbidden("seu perfil não tem acesso a esta área"))
	})
}

func operatorFrom(ctx context.Context) operatorSession {
	sess, _ := ctx.Value(operatorCtxKey{}).(operatorSession)
	return sess
}

func (s *Server) operatorLogin(w http.ResponseWriter, r *http.Request) {
	if s.backoffice == nil {
		s.writeError(w, r, lessonplan.NotFound("backoffice desativado"))
		return
	}
	var req operatorLoginRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// O login não passa por operatorOnly: a origem (IP) entra aqui, para a
	// auditoria do "Entrou no backoffice" (§3.7).
	sess, err := s.backoffice.OperatorLogin(backoffice.WithOrigin(r.Context(), s.clientIP(r)), req.Email, req.Password)
	if err != nil {
		if backoffice.IsOperatorUnauthorized(err) {
			s.writeError(w, r, errUnauthenticated("e-mail ou senha inválidos"))
			return
		}
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, operatorSessionResponse{
		AccessToken: sess.Token, ExpiresAt: sess.ExpiresAt.UTC(),
		Operator: toOperatorResponse(sess.Operator),
	})
}

// operatorRefresh troca o token válido por um novo (BO-02): a tela chama
// enquanto o operador usa. Vencido, inválido ou além do teto da sessão: 401.
func (s *Server) operatorRefresh(w http.ResponseWriter, r *http.Request) {
	if s.backoffice == nil {
		s.writeError(w, r, lessonplan.NotFound("backoffice desativado"))
		return
	}
	token := bearerToken(r)
	if token == "" {
		s.writeError(w, r, errUnauthenticated("sessão de operador ausente"))
		return
	}
	vctx, cancel := context.WithTimeout(r.Context(), sessionCheckTimeout)
	sess, err := s.backoffice.RefreshOperator(vctx, token)
	cancel()
	if backoffice.IsOperatorUnauthorized(err) {
		s.writeError(w, r, errUnauthenticated("sessão de operador inválida"))
		return
	}
	if err != nil {
		s.writeError(w, r, errUnavailable("o banco de dados não respondeu; a API está no ar"))
		return
	}
	writeJSON(w, http.StatusOK, operatorSessionResponse{
		AccessToken: sess.Token, ExpiresAt: sess.ExpiresAt.UTC(),
		Operator: toOperatorResponse(sess.Operator),
	})
}

func (s *Server) operatorLogout(w http.ResponseWriter, r *http.Request) {
	if err := s.backoffice.OperatorLogout(r.Context(), operatorFrom(r.Context()).jti); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) operatorMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toOperatorResponse(operatorFrom(r.Context()).ref))
}

func (s *Server) toSchoolResponse(st backoffice.SchoolStats) schoolResponse {
	sc := st.School
	a, c := sc.Address, sc.Contact
	return schoolResponse{
		ID: sc.ID, URL: s.slugURL(sc.URLSlug()), Name: sc.Name, LegalName: sc.LegalName, CNPJ: sc.CNPJ,
		Address: addressJSON{CEP: a.CEP, Street: a.Street, Number: a.Number, Complement: a.Complement, District: a.District, City: a.City, UF: a.UF},
		Contact: contactJSON{Name: c.Name, Email: c.Email, Phone: c.Phone},
		Status:  string(sc.Status), CreatedAt: sc.CreatedAt.UTC(),
		Users: st.Users, Pending: st.Pending, Active: st.Active, Disabled: st.Disabled,
		Students: st.Students, Classes: st.Classes,
		Modules:        modulesToStrings(sc.EnabledModules()),
		TeachersActive: st.Teachers.Active, TeachersPending: st.Teachers.Pending, TeacherLimit: sc.TeacherLimit,
		Onboarding: st.Onboarding, StalledDays: st.StalledDays, Finance: financeOf(st.Billing), Contract: contractBrief(st.Billing),
	}
}

func financeOf(b *backoffice.SchoolBilling) string {
	if b == nil {
		return contract.FinanceNoContract
	}
	return b.Finance
}

func contractBrief(b *backoffice.SchoolBilling) *schoolContractBrief {
	if b == nil {
		return nil
	}
	return &schoolContractBrief{EndsOn: b.EndsOn, Expired: b.Expired, Expiring: b.Expiring, MonthlyCents: b.MonthlyCents, OverdueCents: b.OverdueCents}
}

func (s *Server) boListSchools(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListSchoolStats(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	orgOf, orgNames, err := s.schoolOrgMaps(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]schoolResponse, 0, len(list))
	for _, st := range list {
		resp := s.toSchoolResponse(st)
		resp.OrganizationID = orgOf[st.School.ID]
		resp.OrganizationName = orgNames[resp.OrganizationID]
		items = append(items, resp)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) schoolOrgMaps(r *http.Request) (map[string]string, map[string]string, error) {
	orgOf, err := s.backoffice.SchoolOrganizations(r.Context())
	if err != nil {
		return nil, nil, err
	}
	names, err := s.backoffice.OrganizationNames(r.Context())
	return orgOf, names, err
}

func (s *Server) boGetSchool(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListSchoolStats(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	for _, st := range list {
		if st.School.ID == r.PathValue("id") {
			resp := s.toSchoolResponse(st)
			if orgOf, names, err := s.schoolOrgMaps(r); err == nil {
				resp.OrganizationID = orgOf[st.School.ID]
				resp.OrganizationName = names[resp.OrganizationID]
			}
			writeJSON(w, http.StatusOK, resp)
			return
		}
	}
	s.writeError(w, r, lessonplan.NotFound("escola não encontrada"))
}

func (s *Server) boCreateSchool(w http.ResponseWriter, r *http.Request) {
	var req schoolProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	mods, err := req.modules()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	sc, err := s.backoffice.CreateSchoolInOrganization(r.Context(), req.OrganizationID, req.ID, req.profile(), mods)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, s.toSchoolResponse(backoffice.SchoolStats{School: *sc}))
}

func (s *Server) boUpdateSchool(w http.ResponseWriter, r *http.Request) {
	var req schoolProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if _, err := s.backoffice.UpdateSchoolProfile(r.Context(), r.PathValue("id"), req.profile()); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.boGetSchool(w, r)
}

func (s *Server) boSchoolStatus(status school.Status) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sc, err := s.backoffice.SetSchoolStatus(r.Context(), r.PathValue("id"), status)
		// Invalida mesmo com erro: a auditoria pode falhar depois da gravação.
		s.schoolGate.Invalidate(r.PathValue("id"))
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, s.toSchoolResponse(backoffice.SchoolStats{School: *sc}))
	}
}

func (s *Server) boSchoolUsers(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.SchoolUsers(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]userViewResponse, 0, len(list))
	for _, u := range list {
		classes := make([]userClassResponse, 0, len(u.Classes))
		for _, c := range u.Classes {
			classes = append(classes, userClassResponse{ID: c.ID, Name: c.Name, Subject: c.Subject})
		}
		items = append(items, userViewResponse{
			ID: u.ID, Name: u.Name, Role: string(u.Role), Login: u.Login, Email: u.Email, Username: u.Username,
			Status: string(u.Status), Classes: classes, CreatedAt: u.CreatedAt.UTC(),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) boSchoolClasses(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.SchoolClasses(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]classViewResponse, 0, len(list))
	for _, c := range list {
		items = append(items, classViewResponse{
			ID: c.ID, Name: c.Name, Grade: c.Grade, Subject: c.Subject, OwnerName: c.OwnerName, Students: c.Students,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// baseURL monta a base dos links: APP_BASE_URL, ou a origem da requisição.
// O backoffice é outro app, então a origem dele não serve de link para a escola:
// no dev (backoffice.localhost:5173) o prefixo cai e sobra o host do app; em
// qualquer outro host de backoffice, sem APP_BASE_URL, é erro e não link quebrado.
func (s *Server) baseURL(r *http.Request) (string, error) {
	if s.appBaseURL != "" {
		return s.appBaseURL, nil
	}
	origin := strings.TrimRight(r.Header.Get("Origin"), "/")
	u, err := url.Parse(origin)
	if origin == "" || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", lessonplan.Invalid("APP_BASE_URL não configurada e origem da requisição ausente")
	}
	if rest, ok := strings.CutPrefix(u.Host, "backoffice."); ok {
		u.Host = rest
		return u.String(), nil
	}
	if strings.Contains(u.Hostname(), "backoffice") {
		return "", lessonplan.Invalid("APP_BASE_URL não configurada: a origem do backoffice não é o endereço do app")
	}
	return origin, nil
}

func inviteURL(base, token string) string { return base + "/convite#token=" + token }

func (s *Server) boInvite(w http.ResponseWriter, r *http.Request) {
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	inv, err := s.backoffice.IssueInviteByID(r.Context(), r.PathValue("id"), backofficeInviteTTL)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, inviteLinkResponse{
		Login: inv.User.Login(), Username: inv.User.Username, Name: inv.User.Name, Link: inviteURL(s.schoolBase(r.Context(), base, inv.User.TenantID), inv.Token), ExpiresAt: inv.ExpiresAt.UTC(),
	})
}

func (s *Server) boUserStatus(status domainid.Status) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.backoffice.SetUserStatusByID(r.Context(), r.PathValue("id"), status)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"id": u.ID, "status": string(u.Status)})
	}
}

func (s *Server) boAudit(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	q := r.URL.Query()
	list, err := s.backoffice.ListAuditFiltered(r.Context(), ports.AuditFilter{
		SchoolID: q.Get("school_id"), OperatorID: q.Get("operator_id"), Action: q.Get("action"),
		ActionPrefix: q.Get("resource"), Target: q.Get("target"),
		From: parseDayStart(q.Get("from")), To: parseDayEnd(q.Get("to")), Limit: limit,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": toAuditItems(list)})
}

func toAuditItems(list []operator.AuditEntry) []auditResponse {
	items := make([]auditResponse, 0, len(list))
	for _, e := range list {
		result := e.Result
		if result == "" {
			result = operator.ResultSuccess
		}
		items = append(items, auditResponse{
			At: e.At.UTC(), OperatorEmail: e.OperatorEmail, Action: e.Action,
			SchoolID: e.SchoolID, Target: e.Target, Detail: e.Detail, Origin: e.Origin, Result: result,
		})
	}
	return items
}

type addUserRequest struct {
	Role     string `json:"role"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// boAddUser cadastra uma pessoa e devolve o link de convite (BO-16).
func (s *Server) boAddUser(w http.ResponseWriter, r *http.Request) {
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req addUserRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	u, err := s.backoffice.AddUser(r.Context(), r.PathValue("id"), backoffice.AddUserInput{
		Role: req.Role, Name: req.Name, Email: req.Email, Username: req.Username,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	exp := u.InviteExpiresAt.UTC()
	writeJSON(w, http.StatusCreated, inviteLinkResponse{
		Login: u.Login, Username: u.Username, Name: u.Name, Link: inviteURL(s.schoolBase(r.Context(), base, r.PathValue("id")), u.InviteToken), ExpiresAt: exp,
	})
}

// parseDayStart lê AAAA-MM-DD como o início do dia em Brasília; vazio ou
// inválido = zero (sem limite).
func parseDayStart(v string) time.Time {
	t, err := time.ParseInLocation(time.DateOnly, v, boZone)
	if err != nil {
		return time.Time{}
	}
	return t
}

// parseDayEnd é o último instante do dia.
func parseDayEnd(v string) time.Time {
	t := parseDayStart(v)
	if t.IsZero() {
		return t
	}
	return t.AddDate(0, 0, 1).Add(-time.Nanosecond)
}

// boZone é o fuso das datas do backoffice (horário de Brasília).
var boZone = time.FixedZone("BRT", -3*3600)
