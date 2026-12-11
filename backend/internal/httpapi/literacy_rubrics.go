package httpapi

import (
	"net/http"
	"time"

	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Rubricas versionadas (SPEC-023 Entrega B).

type rubricLevelJSON struct {
	Code       string `json:"code"`
	Label      string `json:"label"`
	Descriptor string `json:"descriptor"`
	Points     int    `json:"points"`
}

type rubricCriterionJSON struct {
	Key         string            `json:"key"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Weight      int               `json:"weight"`
	Levels      []rubricLevelJSON `json:"levels"`
}

type rubricJSON struct {
	ID          string                `json:"id"`
	RubricID    string                `json:"rubric_id"`
	Version     int                   `json:"version"`
	Global      bool                  `json:"global"`
	Name        string                `json:"name"`
	Stage       string                `json:"stage"`
	Grades      []string              `json:"grades"`
	Genres      []string              `json:"genres"`
	Criteria    []rubricCriterionJSON `json:"criteria"`
	Status      string                `json:"status"`
	Provisional bool                  `json:"provisional"`
	// Kind é "enem" na matriz ENEM (pontos de 0 a 200 por competência); vazio nas rubricas comuns.
	Kind       string    `json:"kind,omitempty"`
	CopiedFrom string    `json:"copied_from,omitempty"`
	CreatedBy  string    `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
}

func toRubricJSON(r *lit.Rubric) rubricJSON {
	out := rubricJSON{ID: r.ID, RubricID: r.RubricID, Version: r.Version, Global: r.Global(), Name: r.Name, Stage: string(r.Stage),
		Status: string(r.Status), Provisional: r.Provisional, Kind: string(r.Kind), CopiedFrom: r.CopiedFrom, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt,
		Grades: []string{}, Genres: []string{}, Criteria: []rubricCriterionJSON{}}
	for _, g := range r.Grades {
		out.Grades = append(out.Grades, string(g))
	}
	for _, g := range r.Genres {
		out.Genres = append(out.Genres, string(g))
	}
	for _, c := range r.Criteria {
		cj := rubricCriterionJSON{Key: c.Key, Name: c.Name, Description: c.Description, Weight: c.Weight, Levels: []rubricLevelJSON{}}
		for _, l := range c.Levels {
			cj.Levels = append(cj.Levels, rubricLevelJSON(l))
		}
		out.Criteria = append(out.Criteria, cj)
	}
	return out
}

type rubricRequest struct {
	Name     string                `json:"name"`
	Stage    string                `json:"stage"`
	Grades   []string              `json:"grades"`
	Genres   []string              `json:"genres"`
	Criteria []rubricCriterionJSON `json:"criteria"`
}

func (req rubricRequest) input() appliteracy.RubricInput {
	in := appliteracy.RubricInput{Name: req.Name, Stage: lit.Stage(req.Stage)}
	for _, g := range req.Grades {
		in.Grades = append(in.Grades, lit.Grade(g))
	}
	for _, g := range req.Genres {
		in.Genres = append(in.Genres, lit.Genre(g))
	}
	for _, c := range req.Criteria {
		cr := lit.Criterion{Key: c.Key, Name: c.Name, Description: c.Description, Weight: c.Weight}
		for _, l := range c.Levels {
			cr.Levels = append(cr.Levels, lit.Level(l))
		}
		in.Criteria = append(in.Criteria, cr)
	}
	return in
}

func (s *Server) listLiteracyRubrics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := s.literacy.ListRubrics(r.Context(), actorFrom(r.Context()), ports.RubricFilter{
		Stage: lit.Stage(q.Get("stage")), Grade: lit.Grade(q.Get("grade")), Genre: lit.Genre(q.Get("genre")),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]rubricJSON, 0, len(list))
	for _, x := range list {
		items = append(items, toRubricJSON(x))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getLiteracyRubric(w http.ResponseWriter, r *http.Request) {
	x, err := s.literacy.GetRubric(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRubricJSON(x))
}

func (s *Server) createLiteracyRubric(w http.ResponseWriter, r *http.Request) {
	var req rubricRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	x, err := s.literacy.CreateRubric(r.Context(), actorFrom(r.Context()), req.input())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRubricJSON(x))
}

func (s *Server) versionLiteracyRubric(w http.ResponseWriter, r *http.Request) {
	var req rubricRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	x, err := s.literacy.NewRubricVersion(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.input())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRubricJSON(x))
}

func (s *Server) duplicateLiteracyRubric(w http.ResponseWriter, r *http.Request) {
	x, err := s.literacy.DuplicateRubric(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRubricJSON(x))
}
