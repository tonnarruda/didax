package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func (s *Server) routeQuestions() {
	if s.questions == nil {
		return
	}
	s.mux.HandleFunc("POST /v1/questions/generate", s.generateQuestions)
	s.mux.HandleFunc("GET /v1/questions", s.listQuestions)
	s.mux.HandleFunc("POST /v1/questions", s.createQuestion)
	s.mux.HandleFunc("GET /v1/questions/{id}", s.getQuestion)
	s.mux.HandleFunc("PATCH /v1/questions/{id}", s.updateQuestion)
	s.mux.HandleFunc("DELETE /v1/questions/{id}", s.deleteQuestion)
}

type questionWrite struct {
	Prompt     string   `json:"prompt"`
	Type       string   `json:"type"`
	Choices    []string `json:"choices"`
	Answer     string   `json:"answer"`
	Difficulty string   `json:"difficulty"`
	Subject    string   `json:"subject"`
	Grade      string   `json:"grade"`
	SkillCodes []string `json:"skill_codes"`
}

func (s *Server) listQuestions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.questions.List(r.Context(), actor, questions.Query{
		Text: r.URL.Query().Get("q"), Type: r.URL.Query().Get("type"),
		Subject: r.URL.Query().Get("subject"), Grade: r.URL.Query().Get("grade"),
	})
	if err != nil {
		writeQuestionError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, questionBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) createQuestion(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req questionWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.questions.Create(r.Context(), actor, question.Input{
		Prompt: req.Prompt, Type: question.Type(req.Type), Choices: req.Choices, Answer: req.Answer,
		Difficulty: question.Difficulty(req.Difficulty), Subject: req.Subject, Grade: req.Grade, SkillCodes: req.SkillCodes,
	})
	if err != nil {
		writeQuestionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, questionBody(item))
}

func (s *Server) getQuestion(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.questions.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeQuestionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, questionBody(item))
}

func (s *Server) updateQuestion(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req questionWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	patch := question.Patch{}
	if req.Prompt != "" {
		patch.Prompt = &req.Prompt
	}
	if req.Type != "" {
		kind := question.Type(req.Type)
		patch.Type = &kind
	}
	if req.Choices != nil {
		patch.Choices = &req.Choices
	}
	if req.Answer != "" {
		patch.Answer = &req.Answer
	}
	if req.Difficulty != "" {
		diff := question.Difficulty(req.Difficulty)
		patch.Difficulty = &diff
	}
	if req.Subject != "" {
		patch.Subject = &req.Subject
	}
	if req.Grade != "" {
		patch.Grade = &req.Grade
	}
	if req.SkillCodes != nil {
		patch.SkillCodes = &req.SkillCodes
	}
	item, err := s.questions.Update(r.Context(), actor, r.PathValue("id"), patch)
	if err != nil {
		writeQuestionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, questionBody(item))
}

func (s *Server) deleteQuestion(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.questions.Delete(r.Context(), actor, r.PathValue("id")); err != nil {
		writeQuestionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) generateQuestions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Subject    string   `json:"subject"`
		Grade      string   `json:"grade"`
		Theme      string   `json:"theme"`
		Count      int      `json:"count"`
		Type       string   `json:"type"`
		Difficulty string   `json:"difficulty"`
		SkillCodes []string `json:"skill_codes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	items, err := s.questions.Generate(r.Context(), actor, questions.GenerateInput{
		Subject: req.Subject, Grade: req.Grade, Theme: req.Theme, Count: req.Count,
		Type: question.Type(req.Type), Difficulty: question.Difficulty(req.Difficulty), SkillCodes: req.SkillCodes,
	})
	if err != nil {
		writeQuestionError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, questionBody(item))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"items": out})
}

func questionBody(item question.Question) map[string]any {
	return map[string]any{
		"id": item.ID, "owner_id": item.OwnerID, "prompt": item.Prompt, "type": item.Type,
		"choices": item.Choices, "answer": item.Answer, "difficulty": item.Difficulty,
		"subject": item.Subject, "grade": item.Grade, "skill_codes": item.SkillCodes,
		"updated_at": item.UpdatedAt.UTC(),
	}
}

func writeQuestionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, questions.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, questions.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, questions.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Revise os dados da questão.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
