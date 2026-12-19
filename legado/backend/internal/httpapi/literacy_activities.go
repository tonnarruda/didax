package httpapi

import (
	"net/http"
	"time"

	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Atividades de produção textual (SPEC-023 Entrega D).

type litActivityJSON struct {
	ID            string     `json:"id"`
	AuthorID      string     `json:"author_id"`
	PromptID      string     `json:"prompt_id"`
	Prompt        promptJSON `json:"prompt"`
	ClassIDs      []string   `json:"class_ids"`
	StudentIDs    []string   `json:"student_ids"`
	Modes         []string   `json:"modes"`
	OpensAt       *time.Time `json:"opens_at"`
	DueAt         *time.Time `json:"due_at"`
	AllowLate     bool       `json:"allow_late"`
	MaxRewrites   int        `json:"max_rewrites"`
	TimeLimit     int        `json:"time_limit_minutes"`
	EnemMode      string     `json:"enem_mode,omitempty"`
	RubricID      string     `json:"rubric_id"`
	RubricVersion int        `json:"rubric_version"`
	Status        string     `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
	PublishedAt   *time.Time `json:"published_at"`
	Warnings      []string   `json:"warnings,omitempty"`
}

func toLitActivityJSON(a *lit.Activity) litActivityJSON {
	out := litActivityJSON{ID: a.ID, AuthorID: a.AuthorID, PromptID: a.PromptID, Prompt: toPromptJSON(&a.Prompt), ClassIDs: nonNilStrings(a.ClassIDs),
		StudentIDs: nonNilStrings(a.StudentIDs), OpensAt: a.OpensAt, DueAt: a.DueAt, AllowLate: a.AllowLate, MaxRewrites: a.MaxRewrites,
		TimeLimit: a.TimeLimitMinutes, EnemMode: string(lit.EnemModeFor(a.Prompt.Grade)),
		RubricID: a.RubricID, RubricVersion: a.RubricVersion, Status: string(a.Status), CreatedAt: a.CreatedAt, PublishedAt: a.PublishedAt,
		Modes: []string{}}
	for _, m := range a.Modes {
		out.Modes = append(out.Modes, string(m))
	}
	return out
}

type litActivityRequest struct {
	PromptID    string     `json:"prompt_id"`
	ClassIDs    []string   `json:"class_ids"`
	StudentIDs  []string   `json:"student_ids"`
	Modes       []string   `json:"modes"`
	OpensAt     *time.Time `json:"opens_at"`
	DueAt       *time.Time `json:"due_at"`
	AllowLate   bool       `json:"allow_late"`
	MaxRewrites int        `json:"max_rewrites"`
	TimeLimit   int        `json:"time_limit_minutes"`
	// Publish cria já publicada (o atalho da tela "Publicar para turmas").
	Publish bool `json:"publish"`
	// InterventionID vincula a redação a uma intervenção (D-23).
	InterventionID string `json:"intervention_id"`
}

func (s *Server) createLiteracyActivity(w http.ResponseWriter, r *http.Request) {
	var req litActivityRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := lit.ActivityInput{PromptID: req.PromptID, ClassIDs: req.ClassIDs, StudentIDs: req.StudentIDs, OpensAt: req.OpensAt,
		DueAt: req.DueAt, AllowLate: req.AllowLate, MaxRewrites: req.MaxRewrites, TimeLimitMinutes: req.TimeLimit, InterventionID: req.InterventionID}
	for _, m := range req.Modes {
		in.Modes = append(in.Modes, lit.Mode(m))
	}
	actor := actorFrom(r.Context())
	res, err := s.literacy.CreateActivity(r.Context(), actor, in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	a := res.Activity
	if req.Publish {
		if a, err = s.literacy.PublishActivity(r.Context(), actor, a.ID); err != nil {
			s.writeError(w, r, err)
			return
		}
	}
	out := toLitActivityJSON(a)
	out.Warnings = res.Warnings
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listLiteracyActivities(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := s.literacy.ListActivities(r.Context(), actorFrom(r.Context()), ports.ActivityFilter{
		Status: lit.ActivityStatus(q.Get("status")), PromptID: q.Get("prompt_id"),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]litActivityJSON, 0, len(list))
	for _, a := range list {
		items = append(items, toLitActivityJSON(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) writeActivity(w http.ResponseWriter, r *http.Request, a *lit.Activity, err error) {
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitActivityJSON(a))
}

func (s *Server) getLiteracyActivity(w http.ResponseWriter, r *http.Request) {
	a, err := s.literacy.GetActivity(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeActivity(w, r, a, err)
}

func (s *Server) publishLiteracyActivity(w http.ResponseWriter, r *http.Request) {
	a, err := s.literacy.PublishActivity(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeActivity(w, r, a, err)
}

func (s *Server) closeLiteracyActivity(w http.ResponseWriter, r *http.Request) {
	a, err := s.literacy.CloseActivity(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeActivity(w, r, a, err)
}
