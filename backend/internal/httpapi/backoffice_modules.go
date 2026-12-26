package httpapi

import (
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Rotas de módulos por escola do backoffice (SPEC-022 MD-40 a MD-42).

func (s *Server) registerBackofficeModules(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/module-catalog", s.operatorCan(operator.PermOrgsRead, s.boModuleCatalog))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/modules", s.operatorCan(operator.PermOrgsRead, s.boSchoolModules))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}/modules", s.operatorCan(operator.PermOrgsWrite, s.boSetSchoolModules))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}/teacher-limit", s.operatorCan(operator.PermOrgsWrite, s.boSetTeacherLimit))
}

type boModulesHiddenJSON struct {
	Materials          int `json:"materials"`
	Quizzes            int `json:"quizzes"`
	OpenLiveSessions   int `json:"open_live_sessions"`
	GuardianLinks      int `json:"guardian_links"`
	LiteracyActivities int `json:"literacy_activities"`
}

type boModulesJSON struct {
	SchoolID string              `json:"school_id"`
	Modules  []string            `json:"modules"`
	Version  int                 `json:"version"`
	Hidden   boModulesHiddenJSON `json:"hidden"`
	// Packages são os atalhos da tela (MD-03): nome → lista.
	Packages map[string][]string `json:"packages"`
	// Catalog é o catálogo de recursos (DIDAX-COM-004), para a tela montar
	// os grupos e conferir as dependências.
	Catalog []school.CatalogItem `json:"catalog"`
	// CacheSeconds é quanto a mudança pode demorar em outra instância da API.
	CacheSeconds int `json:"cache_seconds"`
	// Limite de professores (LP-01): 0 = sem limite; ocupam vaga os ativos
	// e os que aguardam senha.
	TeacherLimit    int `json:"teacher_limit"`
	TeachersActive  int `json:"teachers_active"`
	TeachersPending int `json:"teachers_pending"`
}

func modulesToStrings(mods []school.Module) []string {
	out := make([]string, len(mods))
	for i, m := range mods {
		out[i] = string(m)
	}
	return out
}

func toBOModules(m *backoffice.SchoolModules) boModulesJSON {
	pkgs := map[string][]string{}
	for _, name := range school.PackageNames() {
		mods, _ := school.PackageModules(name)
		pkgs[name] = modulesToStrings(mods)
	}
	h := m.Hidden
	return boModulesJSON{
		SchoolID: m.SchoolID, Modules: modulesToStrings(m.Modules), Version: m.Version,
		Hidden: boModulesHiddenJSON{
			Materials: h.Materials, Quizzes: h.Quizzes, OpenLiveSessions: h.OpenLiveSessions,
			GuardianLinks: h.GuardianLinks, LiteracyActivities: h.LiteracyActivities,
		},
		Packages:     pkgs,
		Catalog:      school.Catalog(),
		CacheSeconds: int(SchoolGateTTL.Seconds()),
		TeacherLimit: m.TeacherLimit, TeachersActive: m.Teachers.Active, TeachersPending: m.Teachers.Pending,
	}
}

// boModuleCatalog devolve o catálogo de recursos e os grupos, para montar
// planos (DIDAX-COM-004).
func (s *Server) boModuleCatalog(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"catalog": school.Catalog(),
		"groups": []map[string]string{
			{"key": school.GroupCore, "label": "Core"},
			{"key": school.GroupGestao, "label": "Gestão"},
			{"key": school.GroupLetramento, "label": "Letramento"},
			{"key": school.GroupFluenciaLeitora, "label": "Fluência Leitora"},
		},
	})
}

func (s *Server) boSchoolModules(w http.ResponseWriter, r *http.Request) {
	m, err := s.backoffice.SchoolModules(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOModules(m))
}

type boSetModulesRequest struct {
	// Modules é a lista completa; nunca um delta.
	Modules []string `json:"modules"`
	Version *int     `json:"version"`
}

func (s *Server) boSetSchoolModules(w http.ResponseWriter, r *http.Request) {
	var req boSetModulesRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.Version == nil || req.Modules == nil {
		s.writeError(w, r, lessonplan.Invalid("informe a lista completa de módulos e a versão lida",
			lessonplan.FieldError{Field: "modules", Reason: "required"}))
		return
	}
	mods := make([]school.Module, len(req.Modules))
	for i, m := range req.Modules {
		mods[i] = school.Module(m)
	}
	id := r.PathValue("id")
	m, err := s.backoffice.SetSchoolModules(r.Context(), id, mods, *req.Version)
	// Invalida mesmo com erro: a auditoria pode falhar depois da gravação.
	s.schoolGate.Invalidate(id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOModules(m))
}

type boTeacherLimitRequest struct {
	TeacherLimit *int `json:"teacher_limit"`
}

// boSetTeacherLimit troca o limite de professores (LP-01); devolve a aba.
func (s *Server) boSetTeacherLimit(w http.ResponseWriter, r *http.Request) {
	var req boTeacherLimitRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.TeacherLimit == nil {
		s.writeError(w, r, lessonplan.Invalid("informe o limite de professores (0 = sem limite)",
			lessonplan.FieldError{Field: "teacher_limit", Reason: "required"}))
		return
	}
	id := r.PathValue("id")
	if _, err := s.backoffice.SetSchoolTeacherLimit(r.Context(), id, *req.TeacherLimit); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.boSchoolModules(w, r)
}
