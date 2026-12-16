package httpapi

import (
	"context"
	"errors"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"mime/multipart"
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
	maxImportBytes      = 10 << 20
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
	ID        string      `json:"id"`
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

type importRowError struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type importUserResponse struct {
	Line            int        `json:"line"`
	Role            string     `json:"role"`
	Name            string     `json:"name"`
	Login           string     `json:"login"`
	Username        string     `json:"username,omitempty"`
	Outcome         string     `json:"outcome"`
	InviteLink      string     `json:"invite_link,omitempty"`
	InviteExpiresAt *time.Time `json:"invite_expires_at,omitempty"`
}

type importClassResponse struct {
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Outcome string `json:"outcome"`
}

type importResponse struct {
	SchoolID    string                `json:"school_id"`
	DryRun      bool                  `json:"dry_run"`
	Errors      []importRowError      `json:"errors"`
	Users       []importUserResponse  `json:"users"`
	Classes     []importClassResponse `json:"classes"`
	Enrollments int                   `json:"enrollments"`
	Failure     string                `json:"failure,omitempty"`
}

type auditResponse struct {
	At            time.Time `json:"at"`
	OperatorEmail string    `json:"operator_email"`
	Action        string    `json:"action"`
	SchoolID      string    `json:"school_id,omitempty"`
	Target        string    `json:"target,omitempty"`
	Detail        string    `json:"detail,omitempty"`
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
	mux.HandleFunc("GET /v1/backoffice/dashboard", s.operatorOnly(s.boDashboard))
	mux.HandleFunc("GET /v1/backoffice/ai-quality", s.operatorOnly(s.boAIQuality))
	mux.HandleFunc("GET /v1/backoffice/schools", s.operatorOnly(s.boListSchools))
	mux.HandleFunc("POST /v1/backoffice/schools", s.operatorOnly(s.boCreateSchool))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}", s.operatorOnly(s.boGetSchool))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}", s.operatorOnly(s.boUpdateSchool))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/suspend", s.operatorOnly(s.boSchoolStatus(school.StatusSuspended)))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/activate", s.operatorOnly(s.boSchoolStatus(school.StatusActive)))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/users", s.operatorOnly(s.boSchoolUsers))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/users", s.operatorOnly(s.boAddUser))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/classes", s.operatorOnly(s.boSchoolClasses))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/history", s.operatorOnly(s.boSchoolHistory))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/import", s.operatorOnly(s.boImport))
	mux.HandleFunc("POST /v1/backoffice/users/{id}/invite", s.operatorOnly(s.boInvite))
	mux.HandleFunc("POST /v1/backoffice/users/{id}/disable", s.operatorOnly(s.boUserStatus(domainid.StatusDisabled)))
	mux.HandleFunc("POST /v1/backoffice/users/{id}/enable", s.operatorOnly(s.boUserStatus(domainid.StatusActive)))
	mux.HandleFunc("GET /v1/backoffice/audit", s.operatorOnly(s.boAudit))
	s.registerBackofficeCredits(mux)
	s.registerBackofficeModules(mux)
	s.registerBackofficeFairUse(mux)
	s.registerBackofficeProposals(mux)
	s.registerBackofficeContracts(mux)
	s.registerBackofficeLetramento(mux)
	s.registerBackofficeOps(mux)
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
		ctx = context.WithValue(ctx, operatorCtxKey{}, operatorSession{ref: ref, jti: jti})
		h(w, r.WithContext(ctx))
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
	sess, err := s.backoffice.OperatorLogin(r.Context(), req.Email, req.Password)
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
		Operator: operatorResponse{ID: sess.Operator.ID, Email: sess.Operator.Email, Name: sess.Operator.Name},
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
		Operator: operatorResponse{ID: sess.Operator.ID, Email: sess.Operator.Email, Name: sess.Operator.Name},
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
	ref := operatorFrom(r.Context()).ref
	writeJSON(w, http.StatusOK, operatorResponse{ID: ref.ID, Email: ref.Email, Name: ref.Name})
}

func toSchoolResponse(st backoffice.SchoolStats) schoolResponse {
	sc := st.School
	a, c := sc.Address, sc.Contact
	return schoolResponse{
		ID: sc.ID, Name: sc.Name, LegalName: sc.LegalName, CNPJ: sc.CNPJ,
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
	items := make([]schoolResponse, 0, len(list))
	for _, st := range list {
		items = append(items, toSchoolResponse(st))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) boGetSchool(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListSchoolStats(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	for _, st := range list {
		if st.School.ID == r.PathValue("id") {
			writeJSON(w, http.StatusOK, toSchoolResponse(st))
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
	sc, err := s.backoffice.CreateSchoolWithPackage(r.Context(), req.ID, req.profile(), req.Package, req.Fluency)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSchoolResponse(backoffice.SchoolStats{School: *sc}))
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
		writeJSON(w, http.StatusOK, toSchoolResponse(backoffice.SchoolStats{School: *sc}))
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

func (s *Server) boImport(w http.ResponseWriter, r *http.Request) {
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	if err := r.ParseMultipartForm(maxImportBytes); err != nil {
		s.writeError(w, r, lessonplan.Invalid("envie os arquivos como multipart/form-data (até 10 MB)"))
		return
	}
	in := backoffice.ImportInput{
		SchoolID:       r.PathValue("id"),
		DryRun:         formBool(r, "dry_run"),
		ReissuePending: formBool(r, "reissue_pending"),
		InviteTTL:      backofficeInviteTTL,
	}
	resp := importResponse{SchoolID: in.SchoolID, DryRun: in.DryRun, Errors: []importRowError{}, Users: []importUserResponse{}, Classes: []importClassResponse{}}
	found := false
	if f, ok, err := formFile(r, "classes"); err != nil {
		s.writeError(w, r, err)
		return
	} else if ok {
		found = true
		rows, errs := backoffice.ParseClassesCSV(f)
		_ = f.Close()
		in.Classes = rows
		resp.Errors = appendRowErrors(resp.Errors, errs)
	}
	if f, ok, err := formFile(r, "users"); err != nil {
		s.writeError(w, r, err)
		return
	} else if ok {
		found = true
		rows, errs := backoffice.ParseUsersCSV(f)
		_ = f.Close()
		in.Users = rows
		resp.Errors = appendRowErrors(resp.Errors, errs)
	}
	if !found {
		s.writeError(w, r, lessonplan.Invalid("envie turmas.csv e/ou usuarios.csv"))
		return
	}
	if len(resp.Errors) > 0 {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	rep, err := s.backoffice.Import(r.Context(), in)
	// Limite de professores: nada foi gravado, é recusa e não falha parcial (LP-04).
	if _, ok := school.IsTeacherLimit(err); ok {
		s.writeError(w, r, err)
		return
	}
	if rep == nil {
		s.writeError(w, r, err)
		return
	}
	if err != nil {
		resp.Failure = err.Error()
	}
	resp.Errors = appendRowErrors(resp.Errors, rep.Errors)
	resp.Enrollments = rep.Enrollments
	for _, u := range rep.Users {
		item := importUserResponse{Line: u.Line, Role: string(u.Role), Name: u.Name, Login: u.Login, Username: u.Username, Outcome: u.Outcome}
		if u.InviteToken != "" {
			exp := u.InviteExpiresAt.UTC()
			item.InviteLink = inviteURL(base, u.InviteToken)
			item.InviteExpiresAt = &exp
		}
		resp.Users = append(resp.Users, item)
	}
	for _, c := range rep.Classes {
		resp.Classes = append(resp.Classes, importClassResponse{Line: c.Line, Code: c.Code, Name: c.Name, Outcome: c.Outcome})
	}
	writeJSON(w, http.StatusOK, resp)
}

func formBool(r *http.Request, key string) bool {
	v, _ := strconv.ParseBool(r.FormValue(key))
	return v
}

func formFile(r *http.Request, key string) (multipart.File, bool, error) {
	f, _, err := r.FormFile(key)
	if errors.Is(err, http.ErrMissingFile) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, lessonplan.Invalid("arquivo " + key + " ilegível")
	}
	return f, true, nil
}

func appendRowErrors(dst []importRowError, errs []backoffice.RowError) []importRowError {
	for _, e := range errs {
		dst = append(dst, importRowError{File: e.File, Line: e.Line, Message: e.Message})
	}
	return dst
}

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
		Login: inv.User.Login(), Username: inv.User.Username, Name: inv.User.Name, Link: inviteURL(base, inv.Token), ExpiresAt: inv.ExpiresAt.UTC(),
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
	list, err := s.backoffice.ListAudit(r.Context(), r.URL.Query().Get("school_id"), limit)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]auditResponse, 0, len(list))
	for _, e := range list {
		items = append(items, auditResponse{
			At: e.At.UTC(), OperatorEmail: e.OperatorEmail, Action: e.Action,
			SchoolID: e.SchoolID, Target: e.Target, Detail: e.Detail,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type addUserRequest struct {
	Role     string   `json:"role"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Username string   `json:"username"`
	ClassIDs []string `json:"class_ids"`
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
		Role: req.Role, Name: req.Name, Email: req.Email, Username: req.Username, Classes: req.ClassIDs,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	exp := u.InviteExpiresAt.UTC()
	writeJSON(w, http.StatusCreated, inviteLinkResponse{
		Login: u.Login, Username: u.Username, Name: u.Name, Link: inviteURL(base, u.InviteToken), ExpiresAt: exp,
	})
}
