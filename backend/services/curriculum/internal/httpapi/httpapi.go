// Package httpapi expõe o catálogo curricular por HTTP (SPEC-001 §5.4, T-13).
//
// Os handlers só traduzem HTTP ↔ caso de uso: nenhuma regra de negócio mora aqui.
// Autenticação e a exigência de platform admin no backoffice são do gateway (BR-11,
// BR-12). Não há rota DELETE (FR-05, AC-15).
package httpapi

import (
	"context"
	"net/http"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
)

// Service é o que os handlers precisam dos casos de uso (internal/app).
type Service interface {
	ListGradeLevels(ctx context.Context) ([]domain.GradeLevel, error)
	SubjectsForGrade(ctx context.Context, gradeLevelID string) ([]domain.SubjectInGrade, error)
	BnccSkills(ctx context.Context, gradeLevelID, subjectID string) ([]domain.BnccSkill, error)
	UpsertGradeLevel(ctx context.Context, code string, in domain.GradeLevelInput) (domain.GradeLevel, bool, error)
	UpsertSubject(ctx context.Context, code string, in domain.SubjectInput) (domain.Subject, bool, error)
	UpsertMatrix(ctx context.Context, in domain.MatrixInput) (domain.GradeSubject, bool, error)
}

// Rotas do catálogo (§5.4).
const (
	RouteGradeLevels      = "GET /api/v1/curriculum/grade-levels"
	RouteGradeSubjects    = "GET /api/v1/curriculum/grade-levels/{gradeLevelId}/subjects"
	RouteBnccSkills       = "GET /api/v1/curriculum/bncc-skills"
	RouteUpsertGradeLevel = "PUT /api/v1/backoffice/curriculum/grade-levels/{code}"
	RouteUpsertSubject    = "PUT /api/v1/backoffice/curriculum/subjects/{code}"
	RouteUpsertMatrix     = "PUT /api/v1/backoffice/curriculum/matrix"
)

// Handlers é o conjunto de handlers HTTP do catálogo.
type Handlers struct {
	svc Service
}

// New cria os handlers.
func New(svc Service) *Handlers { return &Handlers{svc: svc} }

// Mount registra as rotas no roteador do gateway.
func (h *Handlers) Mount(r *gateway.Router) {
	r.HandleFunc(RouteGradeLevels, h.listGradeLevels)
	r.HandleFunc(RouteGradeSubjects, h.listGradeSubjects)
	r.HandleFunc(RouteBnccSkills, h.listBnccSkills)
	r.HandleFunc(RouteUpsertGradeLevel, h.upsertGradeLevel)
	r.HandleFunc(RouteUpsertSubject, h.upsertSubject)
	r.HandleFunc(RouteUpsertMatrix, h.upsertMatrix)
}

// --- respostas ------------------------------------------------------------------------

// List é o envelope das listas: deixa espaço para paginação sem quebrar clientes.
type List[T any] struct {
	Items []T `json:"items"`
}

// GradeLevelJSON é uma série na API.
type GradeLevelJSON struct {
	ID             string `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	EducationStage string `json:"educationStage"`
	AgeGroup       string `json:"ageGroup,omitempty"`
	SortOrder      int    `json:"sortOrder"`
	IsActive       bool   `json:"isActive"`
}

// SubjectJSON é uma disciplina na API.
type SubjectJSON struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	IsActive bool   `json:"isActive"`
}

// GradeSubjectJSON é uma disciplina da matriz de uma série.
type GradeSubjectJSON struct {
	ID                   string `json:"id"`
	Code                 string `json:"code"`
	Name                 string `json:"name"`
	IsMandatory          bool   `json:"isMandatory"`
	WeeklyLessonsDefault int    `json:"weeklyLessonsDefault"`
}

// MatrixEntryJSON é uma entrada da matriz devolvida pelo backoffice.
type MatrixEntryJSON struct {
	ID                   string `json:"id"`
	GradeLevelID         string `json:"gradeLevelId"`
	SubjectID            string `json:"subjectId"`
	GradeLevelCode       string `json:"gradeLevelCode"`
	SubjectCode          string `json:"subjectCode"`
	IsMandatory          bool   `json:"isMandatory"`
	WeeklyLessonsDefault int    `json:"weeklyLessonsDefault"`
	IsActive             bool   `json:"isActive"`
}

// BnccSkillJSON é uma habilidade na API.
type BnccSkillJSON struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	Stage         string `json:"stage"`
	BnccComponent string `json:"bnccComponent"`
	AgeGroup      string `json:"ageGroup,omitempty"`
	Description   string `json:"description"`
}

func gradeJSON(g domain.GradeLevel) GradeLevelJSON {
	return GradeLevelJSON{ID: g.ID, Code: g.Code, Name: g.Name, EducationStage: string(g.EducationStage), AgeGroup: g.AgeGroup, SortOrder: g.SortOrder, IsActive: g.IsActive}
}

// --- consultas ------------------------------------------------------------------------

func (h *Handlers) listGradeLevels(w http.ResponseWriter, r *http.Request) {
	grades, err := h.svc.ListGradeLevels(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := List[GradeLevelJSON]{Items: make([]GradeLevelJSON, len(grades))}
	for i, g := range grades {
		out.Items[i] = gradeJSON(g)
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) listGradeSubjects(w http.ResponseWriter, r *http.Request) {
	subs, err := h.svc.SubjectsForGrade(r.Context(), r.PathValue("gradeLevelId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := List[GradeSubjectJSON]{Items: make([]GradeSubjectJSON, len(subs))}
	for i, s := range subs {
		out.Items[i] = GradeSubjectJSON{ID: s.ID, Code: s.Code, Name: s.Name, IsMandatory: s.IsMandatory, WeeklyLessonsDefault: s.WeeklyLessonsDefault}
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) listBnccSkills(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	skills, err := h.svc.BnccSkills(r.Context(), q.Get("gradeLevelId"), q.Get("subjectId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := List[BnccSkillJSON]{Items: make([]BnccSkillJSON, len(skills))}
	for i, s := range skills {
		out.Items[i] = BnccSkillJSON{ID: s.ID, Code: s.Code, Stage: s.Stage, BnccComponent: s.BnccComponent, AgeGroup: s.AgeGroup, Description: s.Description}
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// --- backoffice -------------------------------------------------------------------------
//
// Os corpos usam ponteiros para distinguir "ausente" de "zero": um PUT sem isActive
// não pode desativar o registro em silêncio. Todo campo é obrigatório.

type gradeLevelBody struct {
	Name           *string `json:"name"`
	EducationStage *string `json:"educationStage"`
	SortOrder      *int    `json:"sortOrder"`
	IsActive       *bool   `json:"isActive"`
}

type subjectBody struct {
	Name     *string `json:"name"`
	IsActive *bool   `json:"isActive"`
}

type matrixBody struct {
	GradeLevelCode       *string `json:"gradeLevelCode"`
	SubjectCode          *string `json:"subjectCode"`
	IsMandatory          *bool   `json:"isMandatory"`
	WeeklyLessonsDefault *int    `json:"weeklyLessonsDefault"`
	IsActive             *bool   `json:"isActive"`
}

func required(f *errs.Fields, field string, present bool) {
	f.Check(present, field, errs.ReasonRequired)
}

func (h *Handlers) upsertGradeLevel(w http.ResponseWriter, r *http.Request) {
	var b gradeLevelBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var f errs.Fields
	required(&f, "name", b.Name != nil)
	required(&f, "educationStage", b.EducationStage != nil)
	required(&f, "sortOrder", b.SortOrder != nil)
	required(&f, "isActive", b.IsActive != nil)
	if err := f.Err(); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	g, created, err := h.svc.UpsertGradeLevel(r.Context(), r.PathValue("code"), domain.GradeLevelInput{
		Name: *b.Name, EducationStage: domain.EducationStage(*b.EducationStage), SortOrder: *b.SortOrder, IsActive: *b.IsActive,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, createdOrOK(created), gradeJSON(g))
}

func (h *Handlers) upsertSubject(w http.ResponseWriter, r *http.Request) {
	var b subjectBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var f errs.Fields
	required(&f, "name", b.Name != nil)
	required(&f, "isActive", b.IsActive != nil)
	if err := f.Err(); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	s, created, err := h.svc.UpsertSubject(r.Context(), r.PathValue("code"), domain.SubjectInput{Name: *b.Name, IsActive: *b.IsActive})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, createdOrOK(created), SubjectJSON{ID: s.ID, Code: s.Code, Name: s.Name, IsActive: s.IsActive})
}

func (h *Handlers) upsertMatrix(w http.ResponseWriter, r *http.Request) {
	var b matrixBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var f errs.Fields
	required(&f, "gradeLevelCode", b.GradeLevelCode != nil)
	required(&f, "subjectCode", b.SubjectCode != nil)
	required(&f, "isMandatory", b.IsMandatory != nil)
	required(&f, "weeklyLessonsDefault", b.WeeklyLessonsDefault != nil)
	required(&f, "isActive", b.IsActive != nil)
	if err := f.Err(); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	in := domain.MatrixInput{
		GradeLevelCode: *b.GradeLevelCode, SubjectCode: *b.SubjectCode, IsMandatory: *b.IsMandatory,
		WeeklyLessonsDefault: *b.WeeklyLessonsDefault, IsActive: *b.IsActive,
	}
	e, created, err := h.svc.UpsertMatrix(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, createdOrOK(created), MatrixEntryJSON{
		ID: e.ID, GradeLevelID: e.GradeLevelID, SubjectID: e.SubjectID, GradeLevelCode: in.GradeLevelCode, SubjectCode: in.SubjectCode,
		IsMandatory: e.IsMandatory, WeeklyLessonsDefault: e.WeeklyLessonsDefault, IsActive: e.IsActive,
	})
}

func createdOrOK(created bool) int {
	if created {
		return http.StatusCreated
	}
	return http.StatusOK
}
