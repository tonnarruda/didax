package httpapi

import (
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type questionRequest struct {
	Prompt     string              `json:"prompt"`
	Type       question.Type       `json:"type"`
	Choices    []string            `json:"choices"`
	Answer     string              `json:"answer"`
	Difficulty question.Difficulty `json:"difficulty"`
	Subject    string              `json:"subject"`
	Grade      string              `json:"grade"`
	SkillCodes []string            `json:"skill_codes"`
	Tags       []string            `json:"tags"`
	// Sugestões da IA ainda não aceitas (F1-17).
	SuggestedSkillCodes []string `json:"suggested_skill_codes"`
}

type questionPatchRequest struct {
	Prompt     *string              `json:"prompt"`
	Type       *question.Type       `json:"type"`
	Choices    *[]string            `json:"choices"`
	Answer     *string              `json:"answer"`
	Difficulty *question.Difficulty `json:"difficulty"`
	Subject    *string              `json:"subject"`
	Grade      *string              `json:"grade"`
	SkillCodes *[]string            `json:"skill_codes"`
	Tags       *[]string            `json:"tags"`
	// Aceitar ou descartar sugestões da IA (F1-17).
	SuggestedSkillCodes *[]string `json:"suggested_skill_codes"`
}

type generateQuestionsRequest struct {
	Theme        string                `json:"theme"`
	Subject      string                `json:"subject"`
	Grade        string                `json:"grade"`
	Count        int                   `json:"count"`
	SkillCodes   []string              `json:"skill_codes"`
	Difficulty   question.Difficulty   `json:"difficulty"`
	Difficulties []question.Difficulty `json:"difficulties"`
	Types        []struct {
		Type  question.Type `json:"type"`
		Count int           `json:"count"`
	} `json:"types"`
}

type questionResponse struct {
	ID         string              `json:"id"`
	Prompt     string              `json:"prompt"`
	Type       question.Type       `json:"type"`
	Choices    []string            `json:"choices"`
	Answer     string              `json:"answer"`
	Difficulty question.Difficulty `json:"difficulty"`
	Subject    string              `json:"subject"`
	Grade      string              `json:"grade"`
	SkillCodes []string            `json:"skill_codes"`
	// SuggestedSkillCodes: sugestões da IA ainda não aceitas (F1-17).
	SuggestedSkillCodes []string `json:"suggested_skill_codes"`
	Tags                []string `json:"tags"`
	CreatedAt           string   `json:"created_at"`
	UpdatedAt           string   `json:"updated_at"`
}

func newQuestionResponse(value *question.Question) questionResponse {
	return questionResponse{
		ID: value.ID, Prompt: value.Prompt, Type: value.Type,
		Choices: emptyStrings(value.Choices), Answer: value.Answer, Difficulty: value.Difficulty,
		Subject: value.Subject, Grade: value.Grade, SkillCodes: emptyStrings(value.SkillCodes),
		SuggestedSkillCodes: emptyStrings(value.SuggestedSkillCodes),
		Tags:                emptyStrings(value.Tags), CreatedAt: value.CreatedAt.UTC().Format(timeRFC3339),
		UpdatedAt: value.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

func (s *Server) createQuestion(w http.ResponseWriter, r *http.Request) {
	if s.questions == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de questões indisponível", nil))
		return
	}
	var req questionRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	value, err := s.questions.Create(r.Context(), actorFrom(r.Context()), questions.CreateInput{
		Prompt: req.Prompt, Type: req.Type, Choices: req.Choices, Answer: req.Answer,
		Difficulty: req.Difficulty, Subject: req.Subject, Grade: req.Grade,
		SkillCodes: req.SkillCodes, SuggestedSkillCodes: req.SuggestedSkillCodes, Tags: req.Tags,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newQuestionResponse(value))
}

func (s *Server) listQuestions(w http.ResponseWriter, r *http.Request) {
	if s.questions == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de questões indisponível", nil))
		return
	}
	q := r.URL.Query()
	values, err := s.questions.List(r.Context(), actorFrom(r.Context()), questions.ListFilter{
		Text: q.Get("q"), Subject: q.Get("subject"), Grade: q.Get("grade"),
		MissingSkills: q.Get("missing_skills") == "1" || q.Get("missing_skills") == "true",
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]questionResponse, 0, len(values))
	for _, value := range values {
		items = append(items, newQuestionResponse(value))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getQuestion(w http.ResponseWriter, r *http.Request) {
	if s.questions == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de questões indisponível", nil))
		return
	}
	value, err := s.questions.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newQuestionResponse(value))
}

func (s *Server) updateQuestion(w http.ResponseWriter, r *http.Request) {
	if s.questions == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de questões indisponível", nil))
		return
	}
	var req questionPatchRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	value, err := s.questions.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), questions.UpdateInput{
		Prompt: req.Prompt, Type: req.Type, Choices: req.Choices, Answer: req.Answer,
		Difficulty: req.Difficulty, Subject: req.Subject, Grade: req.Grade,
		SkillCodes: req.SkillCodes, SuggestedSkillCodes: req.SuggestedSkillCodes, Tags: req.Tags,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newQuestionResponse(value))
}

func (s *Server) deleteQuestion(w http.ResponseWriter, r *http.Request) {
	if s.questions == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de questões indisponível", nil))
		return
	}
	if err := s.questions.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) generateQuestions(w http.ResponseWriter, r *http.Request) {
	if s.questions == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de questões indisponível", nil))
		return
	}
	var req generateQuestionsRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// Cobra por lote de até 10 questões (revisão de dez/2026): a quantidade
	// vem do pedido, antes de chamar a IA.
	r, ok := s.chargeAI(w, r, actorFrom(r.Context()), usage.FeatureQuestions, credits.QuestionBatches(req.Count))
	if !ok {
		return
	}
	sse, r := itemStream(w, r, req.Count)
	values, err := s.questions.Generate(r.Context(), actorFrom(r.Context()), questions.GenerateInput{
		Theme: req.Theme, Subject: req.Subject, Grade: req.Grade, Count: req.Count, SkillCodes: req.SkillCodes,
		Difficulty: req.Difficulty, Difficulties: req.Difficulties,
		Types: mapQuestionTypes(req.Types),
	})
	var body map[string]any
	if err == nil {
		items := make([]questionResponse, 0, len(values))
		for _, value := range values {
			items = append(items, newQuestionResponse(value))
		}
		body = map[string]any{"items": items}
	}
	if s.finishStream(sse, r, err, body) {
		return
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, body)
}

func emptyStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func mapQuestionTypes(values []struct {
	Type  question.Type `json:"type"`
	Count int           `json:"count"`
}) []ports.QuestionTypeCount {
	if len(values) == 0 {
		return nil
	}
	out := make([]ports.QuestionTypeCount, 0, len(values))
	for _, item := range values {
		out = append(out, ports.QuestionTypeCount{Type: item.Type, Count: item.Count})
	}
	return out
}
