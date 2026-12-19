package httpapi

import (
	"net/http"
	"time"

	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Propostas de produção textual (SPEC-023 Entrega C).

type motivatingJSON struct {
	Title  string `json:"title"`
	Body   string `json:"body"`
	Source string `json:"source"`
}

type promptJSON struct {
	ID                  string           `json:"id"`
	AuthorID            string           `json:"author_id"`
	Title               string           `json:"title"`
	Theme               string           `json:"theme"`
	Description         string           `json:"description"`
	Stage               string           `json:"stage"`
	Grade               string           `json:"grade"`
	Genre               string           `json:"genre"`
	Goal                string           `json:"goal"`
	Instructions        string           `json:"instructions"`
	MinWords            int              `json:"min_words"`
	MaxWords            int              `json:"max_words"`
	SkillCodes          []string         `json:"skill_codes"`
	SuggestedSkillCodes []string         `json:"suggested_skill_codes"`
	RubricID            string           `json:"rubric_id"`
	MotivatingTexts     []motivatingJSON `json:"motivating_texts"`
	Shared              bool             `json:"shared"`
	Status              string           `json:"status"`
	Origin              string           `json:"origin"`
	CopiedFrom          string           `json:"copied_from,omitempty"`
	Version             int              `json:"version"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`
}

func toPromptJSON(p *lit.WritingPrompt) promptJSON {
	out := promptJSON{ID: p.ID, AuthorID: p.AuthorID, Title: p.Title, Theme: p.Theme, Description: p.Description, Stage: string(p.Stage),
		Grade: string(p.Grade), Genre: string(p.Genre), Goal: p.Goal, Instructions: p.Instructions, MinWords: p.MinWords, MaxWords: p.MaxWords,
		SkillCodes: nonNilStrings(p.SkillCodes), SuggestedSkillCodes: nonNilStrings(p.SuggestedSkillCodes), RubricID: p.RubricID,
		Shared: p.Shared, Status: string(p.Status), Origin: string(p.Origin), CopiedFrom: p.CopiedFrom, Version: p.Version,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, MotivatingTexts: []motivatingJSON{}}
	for _, t := range p.MotivatingTexts {
		out.MotivatingTexts = append(out.MotivatingTexts, motivatingJSON(t))
	}
	return out
}

func nonNilStrings(xs []string) []string {
	if xs == nil {
		return []string{}
	}
	return xs
}

type promptRequest struct {
	Title               string           `json:"title"`
	Theme               string           `json:"theme"`
	Description         string           `json:"description"`
	Grade               string           `json:"grade"`
	Genre               string           `json:"genre"`
	Goal                string           `json:"goal"`
	Instructions        string           `json:"instructions"`
	MinWords            int              `json:"min_words"`
	MaxWords            int              `json:"max_words"`
	SkillCodes          []string         `json:"skill_codes"`
	SuggestedSkillCodes []string         `json:"suggested_skill_codes"`
	RubricID            string           `json:"rubric_id"`
	MotivatingTexts     []motivatingJSON `json:"motivating_texts"`
	Shared              bool             `json:"shared"`
	ExpectedVersion     int              `json:"expected_version"`
}

func (req promptRequest) input() lit.PromptInput {
	in := lit.PromptInput{Title: req.Title, Theme: req.Theme, Description: req.Description, Grade: lit.Grade(req.Grade),
		Genre: lit.Genre(req.Genre), Goal: req.Goal, Instructions: req.Instructions, MinWords: req.MinWords, MaxWords: req.MaxWords,
		SkillCodes: req.SkillCodes, SuggestedSkillCodes: req.SuggestedSkillCodes, RubricID: req.RubricID, Shared: req.Shared}
	for _, t := range req.MotivatingTexts {
		in.MotivatingTexts = append(in.MotivatingTexts, lit.MotivatingText(t))
	}
	return in
}

func (s *Server) writePrompt(w http.ResponseWriter, r *http.Request, status int, p *lit.WritingPrompt, err error) {
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, status, toPromptJSON(p))
}

func (s *Server) listWritingPrompts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := s.literacy.ListPrompts(r.Context(), actorFrom(r.Context()), ports.PromptFilter{
		Grade: lit.Grade(q.Get("grade")), Genre: lit.Genre(q.Get("genre")), Origin: lit.PromptOrigin(q.Get("origin")),
		Status: lit.PromptStatus(q.Get("status")), SkillCode: q.Get("skill"), Query: q.Get("q"),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]promptJSON, 0, len(list))
	for _, p := range list {
		items = append(items, toPromptJSON(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createWritingPrompt(w http.ResponseWriter, r *http.Request) {
	var req promptRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.literacy.CreatePrompt(r.Context(), actorFrom(r.Context()), req.input())
	s.writePrompt(w, r, http.StatusCreated, p, err)
}

func (s *Server) getWritingPrompt(w http.ResponseWriter, r *http.Request) {
	p, err := s.literacy.GetPrompt(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writePrompt(w, r, http.StatusOK, p, err)
}

func (s *Server) updateWritingPrompt(w http.ResponseWriter, r *http.Request) {
	var req promptRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.literacy.UpdatePrompt(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.input(), req.ExpectedVersion)
	s.writePrompt(w, r, http.StatusOK, p, err)
}

func (s *Server) approveWritingPrompt(w http.ResponseWriter, r *http.Request) {
	p, err := s.literacy.ApprovePrompt(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writePrompt(w, r, http.StatusOK, p, err)
}

func (s *Server) copyWritingPrompt(w http.ResponseWriter, r *http.Request) {
	p, err := s.literacy.CopyPrompt(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writePrompt(w, r, http.StatusCreated, p, err)
}

func (s *Server) archiveWritingPrompt(w http.ResponseWriter, r *http.Request) {
	p, err := s.literacy.ArchivePrompt(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writePrompt(w, r, http.StatusOK, p, err)
}

type generatePromptRequest struct {
	Grade      string   `json:"grade"`
	Genre      string   `json:"genre"`
	Goal       string   `json:"goal"`
	Theme      string   `json:"theme"`
	SkillCodes []string `json:"skill_codes"`
	RubricID   string   `json:"rubric_id"`
}

func (s *Server) generateWritingPrompt(w http.ResponseWriter, r *http.Request) {
	var req generatePromptRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.literacy.GeneratePrompt(r.Context(), actorFrom(r.Context()), appliteracy.GenerateInput{
		Grade: lit.Grade(req.Grade), Genre: lit.Genre(req.Genre), Goal: req.Goal, Theme: req.Theme, SkillCodes: req.SkillCodes, RubricID: req.RubricID,
	})
	s.writePrompt(w, r, http.StatusCreated, p, err)
}
