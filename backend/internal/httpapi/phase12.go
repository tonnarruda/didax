package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

func (s *Server) routePhase12() {
	if s.quizzes == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/quizzes", s.listQuizzes)
	s.mux.HandleFunc("POST /v1/quizzes", s.createQuiz)
	s.mux.HandleFunc("POST /v1/quizzes/generate", s.generateQuiz)
	s.mux.HandleFunc("GET /v1/quizzes/{id}", s.getQuiz)
	s.mux.HandleFunc("PATCH /v1/quizzes/{id}", s.updateQuiz)
	s.mux.HandleFunc("DELETE /v1/quizzes/{id}", s.trashQuiz)
	s.mux.HandleFunc("POST /v1/quizzes/{id}/restore", s.restoreQuiz)
	s.mux.HandleFunc("POST /v1/quizzes/{id}/duplicate", s.duplicateQuiz)
	s.mux.HandleFunc("POST /v1/quizzes/{id}/import-questions", s.importQuizQuestions)
	s.mux.HandleFunc("POST /v1/quizzes/{id}/questions/{qid}/image", s.attachQuizImage)
	s.mux.HandleFunc("GET /v1/quizzes/{id}/export.pdf", s.exportQuizPDF)
	s.mux.HandleFunc("POST /v1/quizzes/{id}/sessions", s.openQuizSession)
	s.mux.HandleFunc("GET /v1/live/sessions/{id}/host", s.hostQuizSession)
	s.mux.HandleFunc("POST /v1/live/sessions/{id}/commands", s.commandQuizSession)
	s.mux.HandleFunc("GET /v1/live/sessions/{id}/report", s.reportQuizSession)
	s.mux.HandleFunc("GET /v1/live/sessions/{id}/report.csv", s.reportQuizCSV)
	s.mux.HandleFunc("POST /v1/live/join", s.joinQuizSession)
	s.mux.HandleFunc("GET /v1/live/sessions/{id}/me", s.liveQuizMe)
	s.mux.HandleFunc("POST /v1/live/sessions/{id}/answers", s.answerQuizSession)
}

func quizInput(r *http.Request) (quizzes.Input, error) {
	var req struct {
		Title     string          `json:"title"`
		Subject   string          `json:"subject"`
		Grade     string          `json:"grade"`
		Questions []quiz.Question `json:"questions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return quizzes.Input{}, err
	}
	return quizzes.Input{Title: req.Title, Subject: req.Subject, Grade: req.Grade, Questions: req.Questions}, nil
}

func (s *Server) listQuizzes(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.quizzes.List(r.Context(), actor, r.URL.Query().Get("trashed") == "1")
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createQuiz(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	in, err := quizInput(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if in.Title == "" {
		in.Title = "Meu quiz"
	}
	item, err := s.quizzes.Create(r.Context(), actor, in)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) generateQuiz(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Theme string `json:"theme"`
		Grade string `json:"grade"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if s.credits != nil {
		if err := s.credits.Consume(r.Context(), actor, 1); err != nil {
			writePhase13Error(w, err)
			return
		}
	}
	item, err := s.quizzes.Generate(r.Context(), actor, req.Theme, req.Grade)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) getQuiz(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.quizzes.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) updateQuiz(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	in, err := quizInput(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.quizzes.Update(r.Context(), actor, r.PathValue("id"), in)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) trashQuiz(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.quizzes.Trash(r.Context(), actor, r.PathValue("id")); err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) restoreQuiz(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.quizzes.Restore(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) duplicateQuiz(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.quizzes.Duplicate(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) importQuizQuestions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		QuestionIDs []string `json:"question_ids"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.quizzes.ImportQuestions(r.Context(), actor, r.PathValue("id"), req.QuestionIDs)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) attachQuizImage(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ImageID string `json:"image_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.quizzes.AttachImage(r.Context(), actor, r.PathValue("id"), r.PathValue("qid"), req.ImageID)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) exportQuizPDF(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.quizzes.ExportPDF(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="quiz.pdf"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(got))
}

func (s *Server) openQuizSession(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.quizzes.OpenSession(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) hostQuizSession(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.quizzes.Host(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) commandQuizSession(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Command string `json:"command"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := s.quizzes.Command(r.Context(), actor, r.PathValue("id"), req.Command); err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) reportQuizSession(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.quizzes.Report(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) reportQuizCSV(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.quizzes.ReportCSV(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(got))
}

func (s *Server) hostTenant(r *http.Request) (string, error) {
	_, sch, err := s.auth.ResolveHost(r.Context(), requestHost(r))
	if err != nil || sch == nil {
		return "", quizzes.ErrNotFound
	}
	return sch.ID, nil
}

func (s *Server) joinQuizSession(w http.ResponseWriter, r *http.Request) {
	tenantID, err := s.hostTenant(r)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	var req struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	userID := ""
	if actor, err := s.actor(r); err == nil {
		userID = actor.UserID
	}
	got, err := s.quizzes.Join(r.Context(), tenantID, req.Code, req.Name, userID)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) liveQuizMe(w http.ResponseWriter, r *http.Request) {
	tenantID, err := s.hostTenant(r)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	item, err := s.quizzes.SessionForPlayer(r.Context(), tenantID, r.PathValue("id"))
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) answerQuizSession(w http.ResponseWriter, r *http.Request) {
	tenantID, err := s.hostTenant(r)
	if err != nil {
		writePhase12Error(w, err)
		return
	}
	var req struct {
		PlayerID string `json:"player_id"`
		Choice   int    `json:"choice"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.quizzes.AnswerInTenant(r.Context(), tenantID, r.PathValue("id"), req.PlayerID, req.Choice); err != nil {
		writePhase12Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func writePhase12Error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, quizzes.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, quizzes.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, quizzes.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Dados inválidos.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
