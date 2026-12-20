package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skip2/go-qrcode"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func (s *Server) routeAssessments() {
	if s.assessments == nil {
		return
	}
	s.mux.HandleFunc("POST /v1/assessments/generate", s.generateAssessment)
	s.mux.HandleFunc("POST /v1/assessments/from-plan", s.createAssessmentFromPlan)
	s.mux.HandleFunc("GET /v1/assessments", s.listAssessments)
	s.mux.HandleFunc("POST /v1/assessments", s.createAssessment)
	s.mux.HandleFunc("GET /v1/assessments/{id}", s.getAssessment)
	s.mux.HandleFunc("PATCH /v1/assessments/{id}", s.updateAssessment)
	s.mux.HandleFunc("DELETE /v1/assessments/{id}", s.deleteAssessment)
	s.mux.HandleFunc("POST /v1/assessments/{id}/publish", s.publishAssessment)
	s.mux.HandleFunc("GET /v1/assessments/{id}/export", s.exportAssessment)
	s.mux.HandleFunc("GET /v1/assessments/{id}/skill-results", s.assessmentSkillResults)
	s.mux.HandleFunc("GET /v1/assessments/{id}/sheets", s.assessmentSheets)
	s.mux.HandleFunc("PUT /v1/assessments/{id}/attempt", s.saveAssessmentAttempt)
	s.mux.HandleFunc("GET /v1/assessments/{id}/attempt", s.getAssessmentAttempt)
}

type assessmentItemWrite struct {
	QuestionID string   `json:"question_id"`
	Prompt     string   `json:"prompt"`
	Type       string   `json:"type"`
	Choices    []string `json:"choices"`
	Answer     string   `json:"answer"`
	Points     float64  `json:"points"`
	SkillCodes []string `json:"skill_codes"`
}

type assessmentWrite struct {
	Title        string                `json:"title"`
	Subject      string                `json:"subject"`
	Grade        string                `json:"grade"`
	ClassIDs     []string              `json:"class_ids"`
	SourcePlanID string                `json:"source_plan_id"`
	Application  string                `json:"application"`
	Items        []assessmentItemWrite `json:"items"`
}

func (s *Server) listAssessments(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.assessments.List(r.Context(), actor, assessments.Query{
		Text: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"),
	})
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, assessmentBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) createAssessment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req assessmentWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.assessments.Create(r.Context(), actor, assessmentInput(req))
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assessmentBody(item))
}

func (s *Server) getAssessment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.assessments.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, assessmentBody(item))
}

func (s *Server) updateAssessment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req assessmentWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	patch := assessment.Patch{}
	if req.Title != "" {
		patch.Title = &req.Title
	}
	if req.Subject != "" {
		patch.Subject = &req.Subject
	}
	if req.Grade != "" {
		patch.Grade = &req.Grade
	}
	if req.ClassIDs != nil {
		patch.ClassIDs = &req.ClassIDs
	}
	if req.Application != "" {
		mode := assessment.Application(req.Application)
		patch.Application = &mode
	}
	if req.Items != nil {
		items := assessmentItems(req.Items)
		patch.Items = &items
	}
	item, err := s.assessments.Update(r.Context(), actor, r.PathValue("id"), patch)
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, assessmentBody(item))
}

func (s *Server) deleteAssessment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.assessments.Delete(r.Context(), actor, r.PathValue("id")); err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) generateAssessment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Title      string   `json:"title"`
		Subject    string   `json:"subject"`
		Grade      string   `json:"grade"`
		Theme      string   `json:"theme"`
		Count      int      `json:"count"`
		ClassIDs   []string `json:"class_ids"`
		SkillCodes []string `json:"skill_codes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.assessments.Generate(r.Context(), actor, assessments.GenerateInput{
		Title: req.Title, Subject: req.Subject, Grade: req.Grade, Theme: req.Theme,
		Count: req.Count, ClassIDs: req.ClassIDs, SkillCodes: req.SkillCodes,
	})
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assessmentBody(item))
}

func (s *Server) createAssessmentFromPlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		PlanID   string   `json:"plan_id"`
		ClassIDs []string `json:"class_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.assessments.CreateFromPlan(r.Context(), actor, req.PlanID, req.ClassIDs)
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assessmentBody(item))
}

func (s *Server) publishAssessment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Application string `json:"application"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.assessments.Publish(r.Context(), actor, r.PathValue("id"), assessment.Application(req.Application))
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, assessmentBody(item))
}

func (s *Server) exportAssessment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	exported, err := s.assessments.Export(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(exported.Items))
	for _, item := range exported.Items {
		items = append(items, assessmentItemBody(item, true))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"title": exported.Title, "subject": exported.Subject, "grade": exported.Grade, "items": items,
	})
}

func (s *Server) assessmentSkillResults(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	results, err := s.assessments.SkillResults(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(results))
	for _, item := range results {
		out = append(out, map[string]any{"code": item.Code, "total": item.Total, "correct": item.Correct})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) assessmentSheets(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	sheets, err := s.assessments.Sheets(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(sheets))
	for _, sheet := range sheets {
		png, err := qrcode.Encode(sheet.QRText, qrcode.Medium, 160)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "Não foi possível gerar o QR.")
			return
		}
		out = append(out, map[string]any{
			"token": sheet.Token, "assessment_id": sheet.AssessmentID, "student_id": sheet.StudentID,
			"student_name": sheet.StudentName, "class_id": sheet.ClassID, "qr_text": sheet.QRText,
			"qr_png": base64.StdEncoding.EncodeToString(png),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) saveAssessmentAttempt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Answers []struct {
			ItemIndex int    `json:"item_index"`
			Text      string `json:"text"`
		} `json:"answers"`
		Submit bool `json:"submit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	answers := make([]assessment.Answer, 0, len(req.Answers))
	for _, answer := range req.Answers {
		answers = append(answers, assessment.Answer{ItemIndex: answer.ItemIndex, Text: answer.Text})
	}
	attempt, err := s.assessments.SaveAttempt(r.Context(), actor, r.PathValue("id"), answers, req.Submit)
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, attemptBody(attempt))
}

func (s *Server) getAssessmentAttempt(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	attempt, err := s.assessments.GetAttempt(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeAssessmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, attemptBody(attempt))
}

func assessmentInput(req assessmentWrite) assessment.Input {
	return assessment.Input{
		Title: req.Title, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs,
		SourcePlanID: req.SourcePlanID, Application: assessment.Application(req.Application),
		Items: assessmentItems(req.Items),
	}
}

func assessmentItems(in []assessmentItemWrite) []assessment.Item {
	out := make([]assessment.Item, 0, len(in))
	for _, item := range in {
		out = append(out, assessment.Item{
			QuestionID: item.QuestionID, Prompt: item.Prompt, Type: question.Type(item.Type),
			Choices: item.Choices, Answer: item.Answer, Points: item.Points, SkillCodes: item.SkillCodes,
		})
	}
	return out
}

func assessmentBody(item assessment.Assessment) map[string]any {
	items := make([]map[string]any, 0, len(item.Items))
	for _, questionItem := range item.Items {
		items = append(items, assessmentItemBody(questionItem, questionItem.Answer != ""))
	}
	return map[string]any{
		"id": item.ID, "owner_id": item.OwnerID, "title": item.Title, "subject": item.Subject, "grade": item.Grade,
		"class_ids": item.ClassIDs, "status": item.Status, "origin": item.Origin, "source_plan_id": item.SourcePlanID,
		"application": item.Application, "items": items, "updated_at": item.UpdatedAt.UTC(),
	}
}

func assessmentItemBody(item assessment.Item, withAnswer bool) map[string]any {
	body := map[string]any{
		"question_id": item.QuestionID, "prompt": item.Prompt, "type": item.Type, "choices": item.Choices,
		"points": item.Points, "skill_codes": item.SkillCodes,
	}
	if withAnswer {
		body["answer"] = item.Answer
	}
	return body
}

func attemptBody(item assessment.Attempt) map[string]any {
	answers := make([]map[string]any, 0, len(item.Answers))
	for _, answer := range item.Answers {
		answers = append(answers, map[string]any{"item_index": answer.ItemIndex, "text": answer.Text})
	}
	return map[string]any{
		"id": item.ID, "assessment_id": item.AssessmentID, "student_id": item.StudentID,
		"answers": answers, "status": item.Status, "score": item.Score, "updated_at": item.UpdatedAt.UTC(),
	}
}

func writeAssessmentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, assessments.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, assessments.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, assessments.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Revise os dados da avaliação.")
	case errors.Is(err, assessments.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Esta avaliação não aceita essa ação.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
