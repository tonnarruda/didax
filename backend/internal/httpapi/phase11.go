package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/literacy"
)

func (s *Server) routePhase11() {
	if s.literacy == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/literacy/overview", s.literacyOverview)
	s.mux.HandleFunc("GET /v1/literacy/rubrics", s.listLiteracyRubrics)
	s.mux.HandleFunc("POST /v1/literacy/rubrics", s.createLiteracyRubric)
	s.mux.HandleFunc("POST /v1/literacy/rubrics/{id}/versions", s.versionLiteracyRubric)
	s.mux.HandleFunc("POST /v1/literacy/rubrics/{id}/duplicate", s.duplicateLiteracyRubric)
	s.mux.HandleFunc("GET /v1/literacy/writing/prompts", s.listWritingPrompts)
	s.mux.HandleFunc("POST /v1/literacy/writing/prompts", s.createWritingPrompt)
	s.mux.HandleFunc("POST /v1/literacy/writing/prompts/generate", s.generateWritingPrompt)
	s.mux.HandleFunc("POST /v1/literacy/writing/prompts/{id}/approve", s.approveWritingPrompt)
	s.mux.HandleFunc("POST /v1/literacy/writing/prompts/{id}/copy", s.copyWritingPrompt)
	s.mux.HandleFunc("POST /v1/literacy/writing/prompts/{id}/archive", s.archiveWritingPrompt)
	s.mux.HandleFunc("GET /v1/literacy/activities", s.listLiteracyActivities)
	s.mux.HandleFunc("POST /v1/literacy/activities", s.createLiteracyActivity)
	s.mux.HandleFunc("POST /v1/literacy/activities/{id}/publish", s.publishLiteracyActivity)
	s.mux.HandleFunc("POST /v1/literacy/activities/{id}/close", s.closeLiteracyActivity)
	s.mux.HandleFunc("GET /v1/literacy/writing/submissions", s.listWritingSubmissions)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions", s.openWritingSubmission)
	s.mux.HandleFunc("PUT /v1/literacy/writing/submissions/{id}/draft", s.saveWritingDraft)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions/{id}/submit", s.submitWriting)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions/{id}/rewrite", s.rewriteWriting)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions/{id}/correct", s.correctWritingAI)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions/{id}/manual", s.manualWriting)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions/{id}/publish", s.publishWriting)
	s.mux.HandleFunc("POST /v1/literacy/activities/{id}/students/{student}/submission", s.openPaperSubmission)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions/{id}/upload", s.uploadWritingPaper)
	s.mux.HandleFunc("POST /v1/literacy/writing/submissions/{id}/validate-transcription", s.validateWritingPaper)
	s.mux.HandleFunc("POST /v1/literacy/reading/texts", s.createReadingText)
	s.mux.HandleFunc("GET /v1/literacy/reading/activities", s.listReadingActivities)
	s.mux.HandleFunc("POST /v1/literacy/reading/activities", s.createReadingActivity)
	s.mux.HandleFunc("POST /v1/literacy/reading/activities/{id}/publish", s.publishReadingActivity)
	s.mux.HandleFunc("POST /v1/literacy/reading/activities/{id}/attempts", s.startReadingAttempt)
	s.mux.HandleFunc("POST /v1/literacy/reading/attempts/{id}/finish", s.finishReadingAttempt)
	s.mux.HandleFunc("GET /v1/literacy/enem/topics", s.listEnemTopics)
	s.mux.HandleFunc("POST /v1/literacy/enem/topics", s.createEnemTopic)
	s.mux.HandleFunc("POST /v1/literacy/enem/topics/{id}/use", s.useEnemTopic)
	s.mux.HandleFunc("GET /v1/literacy/progress", s.literacyProgress)
	s.mux.HandleFunc("GET /v1/literacy/interventions", s.listLiteracyInterventions)
	s.mux.HandleFunc("POST /v1/literacy/interventions", s.createLiteracyIntervention)
	s.mux.HandleFunc("GET /v1/literacy/access", s.getLiteracyAccess)
	s.mux.HandleFunc("PUT /v1/literacy/access", s.setLiteracyAccess)
}

func (s *Server) literacyOverview(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.literacy.Overview(r.Context(), actor, r.URL.Query().Get("class_id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) listLiteracyRubrics(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.literacy.ListRubrics(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createLiteracyRubric(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.CreateRubric(r.Context(), actor, req.Name)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) versionLiteracyRubric(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.VersionRubric(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) duplicateLiteracyRubric(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.DuplicateRubric(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) listWritingPrompts(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.literacy.ListPrompts(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createWritingPrompt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req literacy.PromptInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.CreatePrompt(r.Context(), actor, req)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) generateWritingPrompt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Theme string `json:"theme"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.literacy.GeneratePrompt(r.Context(), actor, req.Theme)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) approveWritingPrompt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.ApprovePrompt(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) copyWritingPrompt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.CopyPrompt(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) archiveWritingPrompt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.ArchivePrompt(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) listLiteracyActivities(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.literacy.ListActivities(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createLiteracyActivity(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		PromptID string `json:"prompt_id"`
		ClassID  string `json:"class_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.CreateActivity(r.Context(), actor, req.PromptID, req.ClassID)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) publishLiteracyActivity(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.PublishActivity(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) closeLiteracyActivity(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.CloseActivity(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) listWritingSubmissions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.literacy.ListSubmissions(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) openWritingSubmission(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ActivityID string `json:"activity_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.OpenSubmission(r.Context(), actor, req.ActivityID)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) saveWritingDraft(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.SaveDraft(r.Context(), actor, r.PathValue("id"), req.Text)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) submitWriting(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.Submit(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) rewriteWriting(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.Rewrite(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) correctWritingAI(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.CorrectAI(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) manualWriting(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Feedback string  `json:"feedback"`
		Score    float64 `json:"score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.ManualCorrect(r.Context(), actor, r.PathValue("id"), req.Feedback, req.Score)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) publishWriting(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.PublishCorrection(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) openPaperSubmission(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.OpenPaper(r.Context(), actor, r.PathValue("id"), r.PathValue("student"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) uploadWritingPaper(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.literacy.UploadPaper(r.Context(), actor, r.PathValue("id"), req.Note)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) validateWritingPaper(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.literacy.ValidateTranscription(r.Context(), actor, r.PathValue("id"), req.Text)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) createReadingText(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.CreateReadingText(r.Context(), actor, req.Title, req.Body)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) listReadingActivities(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.literacy.ListReadingActivities(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createReadingActivity(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		TextID  string `json:"text_id"`
		ClassID string `json:"class_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.CreateReadingActivity(r.Context(), actor, req.TextID, req.ClassID)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) publishReadingActivity(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.PublishReading(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) startReadingAttempt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.literacy.StartReading(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) finishReadingAttempt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Audio   string `json:"audio"`
		Seconds int    `json:"seconds"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.literacy.FinishReading(r.Context(), actor, r.PathValue("id"), req.Audio, req.Seconds)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) listEnemTopics(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.literacy.ListEnemTopics(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createEnemTopic(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.CreateEnemTopic(r.Context(), actor, req.Title)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) useEnemTopic(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ClassID string `json:"class_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.literacy.UseEnemTopic(r.Context(), actor, r.PathValue("id"), req.ClassID)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) literacyProgress(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.literacy.Progress(r.Context(), actor, r.URL.Query().Get("student_id"))
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) listLiteracyInterventions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.literacy.ListLiteracyInterventions(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createLiteracyIntervention(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ClassID   string `json:"class_id"`
		StudentID string `json:"student_id"`
		Skill     string `json:"skill"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.literacy.CreateLiteracyIntervention(r.Context(), actor, req.ClassID, req.StudentID, req.Skill)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) getLiteracyAccess(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	ids, err := s.literacy.Access(r.Context(), actor)
	if err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"teacher_ids": ids})
}

func (s *Server) setLiteracyAccess(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		TeacherIDs []string `json:"teacher_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.literacy.SetAccess(r.Context(), actor, req.TeacherIDs); err != nil {
		writePhase11Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func writePhase11Error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, literacy.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, literacy.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, literacy.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Dados inválidos.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
