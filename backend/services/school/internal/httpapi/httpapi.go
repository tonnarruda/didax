// Package httpapi expõe o school-service por HTTP (SPEC-003 §6.1..§6.3, §6.6).
//
// Os handlers só traduzem HTTP ↔ caso de uso. Autenticação, escola ativa
// (X-School-Id conferido contra o vínculo) e platform admin no backoffice são do
// gateway; as permissões por papel (§6.7), dos casos de uso.
package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/school/internal/app"
	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/services/school/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Service é o que os handlers precisam dos casos de uso.
type Service interface {
	CreateSchool(ctx context.Context, actorUserID string, in app.CreateSchoolInput) (app.CreateSchoolResult, error)
	ListSchools(ctx context.Context, f store.SchoolFilter) ([]app.SchoolSummary, error)
	CurrentSchool(ctx context.Context, rc reqctx.RequestContext) (domain.School, error)
	UpdateCurrentSchool(ctx context.Context, rc reqctx.RequestContext, ch domain.SchoolChange) (domain.School, error)
	ListAcademicYears(ctx context.Context, rc reqctx.RequestContext) ([]domain.AcademicYear, error)
	CreateAcademicYear(ctx context.Context, rc reqctx.RequestContext, year int) (domain.AcademicYear, error)
	ActivateAcademicYear(ctx context.Context, rc reqctx.RequestContext, id string) (domain.AcademicYear, error)
	CloseAcademicYear(ctx context.Context, rc reqctx.RequestContext, id string) (domain.AcademicYear, error)
	CreateClassGroup(ctx context.Context, rc reqctx.RequestContext, in app.CreateClassGroupInput) (app.ClassGroupView, error)
	ListClassGroups(ctx context.Context, rc reqctx.RequestContext, f app.ListFilter) ([]app.ClassGroupView, error)
	GetClassGroup(ctx context.Context, rc reqctx.RequestContext, id string) (app.ClassGroupView, error)
	UpdateClassGroup(ctx context.Context, rc reqctx.RequestContext, id string, ch domain.ClassGroupChange) (app.ClassGroupView, error)
	ReplaceSubjects(ctx context.Context, rc reqctx.RequestContext, id string, reqs []domain.SubjectRequest) (app.ClassGroupView, error)
	SeatUsage(ctx context.Context, rc reqctx.RequestContext) (app.SeatsView, error)
}

// Rotas (§6.1..§6.3, §6.6).
const (
	RouteCreateSchool    = "POST /api/v1/backoffice/schools"
	RouteListSchools     = "GET /api/v1/backoffice/schools"
	RouteCurrentSchool   = "GET /api/v1/schools/current"
	RouteUpdateSchool    = "PATCH /api/v1/schools/current"
	RouteListYears       = "GET /api/v1/schools/current/academic-years"
	RouteCreateYear      = "POST /api/v1/schools/current/academic-years"
	RouteActivateYear    = "POST /api/v1/schools/current/academic-years/{id}/activate"
	RouteCloseYear       = "POST /api/v1/schools/current/academic-years/{id}/close"
	RouteCreateGroup     = "POST /api/v1/schools/current/class-groups"
	RouteListGroups      = "GET /api/v1/schools/current/class-groups"
	RouteGetGroup        = "GET /api/v1/schools/current/class-groups/{id}"
	RouteUpdateGroup     = "PATCH /api/v1/schools/current/class-groups/{id}"
	RouteReplaceSubjects = "PUT /api/v1/schools/current/class-groups/{id}/subjects"
	RouteSeats           = "GET /api/v1/schools/current/seats"
)

// Handlers é o conjunto de handlers HTTP da escola.
type Handlers struct {
	svc Service
}

// New cria os handlers.
func New(svc Service) *Handlers { return &Handlers{svc: svc} }

// Mount registra as rotas no roteador do gateway.
func (h *Handlers) Mount(r *gateway.Router) {
	r.HandleFunc(RouteCreateSchool, h.createSchool)
	r.HandleFunc(RouteListSchools, h.listSchools)
	r.HandleFunc(RouteCurrentSchool, h.currentSchool)
	r.HandleFunc(RouteUpdateSchool, h.updateSchool)
	r.HandleFunc(RouteListYears, h.listYears)
	r.HandleFunc(RouteCreateYear, h.createYear)
	r.HandleFunc(RouteActivateYear, h.activateYear)
	r.HandleFunc(RouteCloseYear, h.closeYear)
	r.HandleFunc(RouteCreateGroup, h.createGroup)
	r.HandleFunc(RouteListGroups, h.listGroups)
	r.HandleFunc(RouteGetGroup, h.getGroup)
	r.HandleFunc(RouteUpdateGroup, h.updateGroup)
	r.HandleFunc(RouteReplaceSubjects, h.replaceSubjects)
	r.HandleFunc(RouteSeats, h.seats)
}

// --- respostas ------------------------------------------------------------------------

// List é o envelope das listas (mesmo formato do catálogo).
type List[T any] struct {
	Items []T `json:"items"`
}

// SchoolJSON é a escola na API. document vem só com dígitos; ausente sem CNPJ.
type SchoolJSON struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Document  string    `json:"document,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// AcademicYearJSON é o ano letivo na API.
type AcademicYearJSON struct {
	ID        string    `json:"id"`
	Year      int       `json:"year"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// InviteJSON é um convite emitido no cadastro da escola.
type InviteJSON struct {
	Role      string    `json:"role"`
	Username  string    `json:"username"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// InviteErrorJSON é um convite que falhou no cadastro (refeito pela FR-31).
type InviteErrorJSON struct {
	Role    string `json:"role"`
	Email   string `json:"email"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CreateSchoolJSON é a resposta 201 da FR-34.
type CreateSchoolJSON struct {
	School       SchoolJSON        `json:"school"`
	AcademicYear AcademicYearJSON  `json:"academicYear"`
	Invites      []InviteJSON      `json:"invites"`
	InviteErrors []InviteErrorJSON `json:"inviteErrors"`
}

// SubscriptionJSON é a assinatura resumida na listagem do backoffice.
type SubscriptionJSON struct {
	PlanCode     string `json:"planCode"`
	Status       string `json:"status"`
	TeacherSeats int    `json:"teacherSeats"`
	// AIMonthlyCredits é a cota mensal de IA negociada (SPEC-004 FR-62).
	AIMonthlyCredits int `json:"aiMonthlyCredits"`
}

// SchoolSummaryJSON é uma linha da listagem do backoffice (FR-36). subscription
// é null enquanto o SchoolCreated não foi processado.
type SchoolSummaryJSON struct {
	SchoolJSON
	Subscription *SubscriptionJSON `json:"subscription"`
	UsedSeats    int               `json:"usedSeats"`
}

// RefJSON é uma referência com nome (série).
type RefJSON struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// TeacherJSON é o professor de uma disciplina.
type TeacherJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GroupSubjectJSON é uma disciplina ativa da turma (FR-43).
type GroupSubjectJSON struct {
	SubjectID     string       `json:"subjectId"`
	Code          string       `json:"code"`
	Name          string       `json:"name"`
	WeeklyLessons int          `json:"weeklyLessons"`
	Teacher       *TeacherJSON `json:"teacher"`
}

// ClassGroupJSON é a turma na API (FR-43, FR-44).
type ClassGroupJSON struct {
	ID             string             `json:"id"`
	AcademicYearID string             `json:"academicYearId"`
	GradeLevel     RefJSON            `json:"gradeLevel"`
	Name           string             `json:"name"`
	Shift          string             `json:"shift"`
	Status         string             `json:"status"`
	Subjects       []GroupSubjectJSON `json:"subjects"`
	CreatedAt      time.Time          `json:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt"`
}

// SeatsJSON são as vagas da escola (FR-55).
type SeatsJSON struct {
	TeacherSeats int `json:"teacherSeats"`
	Used         int `json:"used"`
	Available    int `json:"available"`
}

func schoolJSON(s domain.School) SchoolJSON {
	return SchoolJSON{ID: s.ID, Name: s.Name, Document: s.Document, Status: string(s.Status), CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt}
}

func yearJSON(y domain.AcademicYear) AcademicYearJSON {
	return AcademicYearJSON{ID: y.ID, Year: y.Year, Status: string(y.Status), CreatedAt: y.CreatedAt, UpdatedAt: y.UpdatedAt}
}

func groupJSON(v app.ClassGroupView) ClassGroupJSON {
	out := ClassGroupJSON{
		ID: v.ID, AcademicYearID: v.AcademicYearID, GradeLevel: RefJSON{ID: v.Grade.ID, Code: v.Grade.Code, Name: v.Grade.Name},
		Name: v.Name, Shift: string(v.Shift), Status: string(v.Status), Subjects: make([]GroupSubjectJSON, len(v.Subjects)),
		CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
	for i, s := range v.Subjects {
		out.Subjects[i] = GroupSubjectJSON{SubjectID: s.SubjectID, Code: s.Code, Name: s.Name, WeeklyLessons: s.WeeklyLessons}
		if s.Teacher != nil {
			out.Subjects[i].Teacher = &TeacherJSON{ID: s.Teacher.ID, Name: s.Teacher.Name}
		}
	}
	return out
}

func rcOf(r *http.Request) reqctx.RequestContext {
	rc, _ := reqctx.From(r.Context())
	return rc
}

// decode lê o corpo; erro já vai respondido.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.DecodeJSON(r, dst); err != nil {
		httpx.WriteError(w, r, err)
		return false
	}
	return true
}

// reply escreve v com o status ou o erro.
func reply[T any](w http.ResponseWriter, r *http.Request, status int, v T, err error) {
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, status, v)
}

// --- escola (FR-34..FR-37) ----------------------------------------------------------------

type personBody struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type createSchoolBody struct {
	Name                string      `json:"name"`
	Document            string      `json:"document"`
	InitialAcademicYear int         `json:"initialAcademicYear"`
	TeacherSeats        *int        `json:"teacherSeats"`
	AIMonthlyCredits    *int        `json:"aiMonthlyCredits"`
	PlanCode            string      `json:"planCode"`
	Admin               *personBody `json:"admin"`
	Coordinator         *personBody `json:"coordinator"`
}

func (h *Handlers) createSchool(w http.ResponseWriter, r *http.Request) {
	var b createSchoolBody
	if !decode(w, r, &b) {
		return
	}
	var f errs.Fields
	f.Check(b.TeacherSeats != nil, "teacherSeats", errs.ReasonRequired)
	f.Check(b.AIMonthlyCredits != nil, "aiMonthlyCredits", errs.ReasonRequired)
	f.Check(b.Admin != nil, "admin", errs.ReasonRequired)
	if err := f.Err(); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	in := app.CreateSchoolInput{
		CreateSchoolInput: domain.CreateSchoolInput{
			Name: b.Name, Document: b.Document, InitialAcademicYear: b.InitialAcademicYear, TeacherSeats: *b.TeacherSeats, PlanCode: b.PlanCode,
			AIMonthlyCredits: *b.AIMonthlyCredits,
		},
		Admin: app.Person{Name: b.Admin.Name, Email: b.Admin.Email},
	}
	if b.Coordinator != nil {
		in.Coordinator = &app.Person{Name: b.Coordinator.Name, Email: b.Coordinator.Email}
	}
	res, err := h.svc.CreateSchool(r.Context(), rcOf(r).UserID, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := CreateSchoolJSON{
		School: schoolJSON(res.School), AcademicYear: yearJSON(res.AcademicYear),
		Invites: []InviteJSON{}, InviteErrors: []InviteErrorJSON{},
	}
	for _, i := range res.Invites {
		out.Invites = append(out.Invites, InviteJSON{Role: i.Role, Username: i.Username, Link: i.Link, ExpiresAt: i.ExpiresAt})
	}
	for _, e := range res.InviteErrors {
		out.InviteErrors = append(out.InviteErrors, InviteErrorJSON{Role: e.Role, Email: e.Email, Code: httpx.Code(e.Kind), Message: e.Message})
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handlers) listSchools(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.svc.ListSchools(r.Context(), store.SchoolFilter{Status: domain.SchoolStatus(q.Get("status")), Query: q.Get("q")})
	out := List[SchoolSummaryJSON]{Items: make([]SchoolSummaryJSON, len(list))}
	for i, s := range list {
		out.Items[i] = SchoolSummaryJSON{SchoolJSON: schoolJSON(s.School), UsedSeats: s.UsedSeats}
		if s.Subscription != nil {
			out.Items[i].Subscription = &SubscriptionJSON{PlanCode: s.Subscription.PlanCode, Status: s.Subscription.Status, TeacherSeats: s.Subscription.TeacherSeats,
				AIMonthlyCredits: s.Subscription.AIMonthlyCredits}
		}
	}
	reply(w, r, http.StatusOK, out, err)
}

func (h *Handlers) currentSchool(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.CurrentSchool(r.Context(), rcOf(r))
	reply(w, r, http.StatusOK, schoolJSON(s), err)
}

type updateSchoolBody struct {
	Name     *string `json:"name"`
	Document *string `json:"document"`
}

func (h *Handlers) updateSchool(w http.ResponseWriter, r *http.Request) {
	var b updateSchoolBody
	if !decode(w, r, &b) {
		return
	}
	s, err := h.svc.UpdateCurrentSchool(r.Context(), rcOf(r), domain.SchoolChange{Name: b.Name, Document: b.Document})
	reply(w, r, http.StatusOK, schoolJSON(s), err)
}

// --- anos letivos (FR-38, FR-39) -----------------------------------------------------------

func (h *Handlers) listYears(w http.ResponseWriter, r *http.Request) {
	years, err := h.svc.ListAcademicYears(r.Context(), rcOf(r))
	out := List[AcademicYearJSON]{Items: make([]AcademicYearJSON, len(years))}
	for i, y := range years {
		out.Items[i] = yearJSON(y)
	}
	reply(w, r, http.StatusOK, out, err)
}

func (h *Handlers) createYear(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Year *int `json:"year"`
	}
	if !decode(w, r, &b) {
		return
	}
	if b.Year == nil {
		httpx.WriteError(w, r, errs.NewInvalid("year", errs.ReasonRequired))
		return
	}
	y, err := h.svc.CreateAcademicYear(r.Context(), rcOf(r), *b.Year)
	reply(w, r, http.StatusCreated, yearJSON(y), err)
}

func (h *Handlers) activateYear(w http.ResponseWriter, r *http.Request) {
	y, err := h.svc.ActivateAcademicYear(r.Context(), rcOf(r), r.PathValue("id"))
	reply(w, r, http.StatusOK, yearJSON(y), err)
}

func (h *Handlers) closeYear(w http.ResponseWriter, r *http.Request) {
	y, err := h.svc.CloseAcademicYear(r.Context(), rcOf(r), r.PathValue("id"))
	reply(w, r, http.StatusOK, yearJSON(y), err)
}

// --- turmas (FR-41..FR-47) -----------------------------------------------------------------

type subjectBody struct {
	SubjectID     string `json:"subjectId"`
	TeacherUserID string `json:"teacherUserId"`
	WeeklyLessons *int   `json:"weeklyLessons"`
}

func subjectRequests(in []subjectBody) []domain.SubjectRequest {
	out := make([]domain.SubjectRequest, len(in))
	for i, s := range in {
		out[i] = domain.SubjectRequest{SubjectID: s.SubjectID, TeacherUserID: s.TeacherUserID, WeeklyLessons: s.WeeklyLessons}
	}
	return out
}

type createGroupBody struct {
	AcademicYearID string        `json:"academicYearId"`
	GradeLevelID   string        `json:"gradeLevelId"`
	Name           string        `json:"name"`
	Shift          string        `json:"shift"`
	Subjects       []subjectBody `json:"subjects"`
}

func (h *Handlers) createGroup(w http.ResponseWriter, r *http.Request) {
	var b createGroupBody
	if !decode(w, r, &b) {
		return
	}
	v, err := h.svc.CreateClassGroup(r.Context(), rcOf(r), app.CreateClassGroupInput{
		AcademicYearID: b.AcademicYearID, GradeLevelID: b.GradeLevelID, Name: b.Name, Shift: domain.Shift(b.Shift),
		Subjects: subjectRequests(b.Subjects),
	})
	reply(w, r, http.StatusCreated, groupJSON(v), err)
}

func (h *Handlers) listGroups(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.svc.ListClassGroups(r.Context(), rcOf(r), app.ListFilter{
		AcademicYearID: q.Get("academicYearId"), Status: domain.ClassGroupStatus(q.Get("status")),
	})
	out := List[ClassGroupJSON]{Items: make([]ClassGroupJSON, len(list))}
	for i, v := range list {
		out.Items[i] = groupJSON(v)
	}
	reply(w, r, http.StatusOK, out, err)
}

func (h *Handlers) getGroup(w http.ResponseWriter, r *http.Request) {
	v, err := h.svc.GetClassGroup(r.Context(), rcOf(r), r.PathValue("id"))
	reply(w, r, http.StatusOK, groupJSON(v), err)
}

type updateGroupBody struct {
	Name   *string `json:"name"`
	Shift  *string `json:"shift"`
	Status *string `json:"status"`
}

func (h *Handlers) updateGroup(w http.ResponseWriter, r *http.Request) {
	var b updateGroupBody
	if !decode(w, r, &b) {
		return
	}
	ch := domain.ClassGroupChange{Name: b.Name}
	if b.Shift != nil {
		s := domain.Shift(*b.Shift)
		ch.Shift = &s
	}
	if b.Status != nil {
		s := domain.ClassGroupStatus(*b.Status)
		ch.Status = &s
	}
	v, err := h.svc.UpdateClassGroup(r.Context(), rcOf(r), r.PathValue("id"), ch)
	reply(w, r, http.StatusOK, groupJSON(v), err)
}

func (h *Handlers) replaceSubjects(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Subjects *[]subjectBody `json:"subjects"`
	}
	if !decode(w, r, &b) {
		return
	}
	if b.Subjects == nil {
		httpx.WriteError(w, r, errs.NewInvalid("subjects", errs.ReasonRequired))
		return
	}
	v, err := h.svc.ReplaceSubjects(r.Context(), rcOf(r), r.PathValue("id"), subjectRequests(*b.Subjects))
	reply(w, r, http.StatusOK, groupJSON(v), err)
}

// --- vagas (FR-55) ------------------------------------------------------------------------

func (h *Handlers) seats(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.SeatUsage(r.Context(), rcOf(r))
	reply(w, r, http.StatusOK, SeatsJSON{TeacherSeats: s.TeacherSeats, Used: s.Used, Available: s.Available}, err)
}
