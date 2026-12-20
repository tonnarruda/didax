package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func (s *Server) routePlans() {
	if s.plans == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/lesson-plans/onboarding", s.planOnboarding)
	s.mux.HandleFunc("GET /v1/bncc/skills", s.searchBNCC)
	s.mux.HandleFunc("POST /v1/lesson-plans/clarify", s.clarifyPlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/generate", s.generatePlan)
	s.mux.HandleFunc("GET /v1/lesson-plans", s.listPlans)
	s.mux.HandleFunc("POST /v1/lesson-plans", s.createPlan)
	s.mux.HandleFunc("GET /v1/lesson-plans/{id}", s.getPlan)
	s.mux.HandleFunc("PATCH /v1/lesson-plans/{id}", s.updatePlan)
	s.mux.HandleFunc("DELETE /v1/lesson-plans/{id}", s.trashPlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/submit-review", s.submitPlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/approve", s.approvePlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/return", s.returnPlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/duplicate", s.duplicatePlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/archive", s.archivePlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/unarchive", s.unarchivePlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/restore", s.restorePlan)
	s.mux.HandleFunc("DELETE /v1/lesson-plans/{id}/purge", s.purgePlan)
	s.mux.HandleFunc("PUT /v1/lesson-plans/{id}/favorite", s.favoritePlan)
	s.mux.HandleFunc("DELETE /v1/lesson-plans/{id}/favorite", s.unfavoritePlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/share", s.sharePlan)
	s.mux.HandleFunc("DELETE /v1/lesson-plans/{id}/share", s.unsharePlan)
	s.mux.HandleFunc("GET /v1/lesson-plans/{id}/versions/diff", s.diffPlanVersions)
	s.mux.HandleFunc("GET /v1/lesson-plans/{id}/versions", s.listPlanVersions)
	s.mux.HandleFunc("GET /v1/lesson-plans/{id}/versions/{number}", s.getPlanVersion)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/versions/{number}/restore", s.restorePlanVersion)
	s.mux.HandleFunc("GET /v1/lesson-plans/{id}/lessons", s.listPlanLessons)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/lessons", s.schedulePlanLesson)
	s.mux.HandleFunc("PUT /v1/lesson-plans/{id}/lessons/{lessonId}/record", s.recordPlanLesson)
	s.mux.HandleFunc("DELETE /v1/lesson-plans/{id}/lessons/{lessonId}", s.unschedulePlanLesson)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/complete", s.completePlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/adaptations", s.adaptPlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/sequence", s.sequencePlan)
	s.mux.HandleFunc("POST /v1/lesson-plans/{id}/ai/{action}", s.applyPlanAI)
	s.mux.HandleFunc("GET /v1/lesson-plans/{id}/export", s.exportPlan)
}

type planWrite struct {
	Title           string             `json:"title"`
	Subject         string             `json:"subject"`
	Grade           string             `json:"grade"`
	ClassIDs        []string           `json:"class_ids"`
	DurationMinutes int                `json:"duration_minutes"`
	Content         lessonplan.Content `json:"content"`
}

func (s *Server) listPlans(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.plans.List(r.Context(), actor, plans.Query{
		Text: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"),
		Subject: r.URL.Query().Get("subject"), Grade: r.URL.Query().Get("grade"),
		Favorite: r.URL.Query().Get("favorite") == "1", Shared: r.URL.Query().Get("shared") == "1",
	})
	if err != nil {
		writePlanError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, planBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) createPlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req planWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	plan, err := s.plans.Create(r.Context(), actor, lessonplan.Info{Title: req.Title, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, DurationMinutes: req.DurationMinutes}, req.Content)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, planBody(plan))
}

func (s *Server) getPlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	plan, err := s.plans.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, planBody(plan))
}

func (s *Server) updatePlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req planWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	plan, err := s.plans.Update(r.Context(), actor, r.PathValue("id"), lessonplan.Info{Title: req.Title, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, DurationMinutes: req.DurationMinutes}, req.Content)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, planBody(plan))
}

func (s *Server) trashPlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Trash(r.Context(), actor, id) })
}

func (s *Server) submitPlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Submit(r.Context(), actor, id) })
}

func (s *Server) approvePlan(w http.ResponseWriter, r *http.Request) {
	s.planComment(w, r, s.plans.Approve)
}

func (s *Server) returnPlan(w http.ResponseWriter, r *http.Request) {
	s.planComment(w, r, s.plans.ReturnPlan)
}

func (s *Server) duplicatePlan(w http.ResponseWriter, r *http.Request) {
	s.planCreated(w, r, func(actor campus.Actor, id string) (lessonplan.Plan, error) {
		return s.plans.Duplicate(r.Context(), actor, id)
	})
}

func (s *Server) archivePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Archive(r.Context(), actor, id) })
}

func (s *Server) unarchivePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Unarchive(r.Context(), actor, id) })
}

func (s *Server) restorePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Restore(r.Context(), actor, id) })
}

func (s *Server) purgePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Purge(r.Context(), actor, id) })
}

func (s *Server) favoritePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Favorite(r.Context(), actor, id, true) })
}

func (s *Server) unfavoritePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.Favorite(r.Context(), actor, id, false) })
}

func (s *Server) sharePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.ShareSchool(r.Context(), actor, id, true) })
}

func (s *Server) unsharePlan(w http.ResponseWriter, r *http.Request) {
	s.planAction(w, r, func(actor campus.Actor, id string) error { return s.plans.ShareSchool(r.Context(), actor, id, false) })
}

func (s *Server) listPlanVersions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.plans.Versions(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getPlanVersion(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	number, _ := strconv.Atoi(r.PathValue("number"))
	item, err := s.plans.Version(r.Context(), actor, r.PathValue("id"), number)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) diffPlanVersions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	from, _ := strconv.Atoi(r.URL.Query().Get("from"))
	to, _ := strconv.Atoi(r.URL.Query().Get("to"))
	left, right, err := s.plans.DiffVersions(r.Context(), actor, r.PathValue("id"), from, to)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"from": left, "to": right})
}

func (s *Server) restorePlanVersion(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	number, _ := strconv.Atoi(r.PathValue("number"))
	plan, err := s.plans.RestoreVersion(r.Context(), actor, r.PathValue("id"), number)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, planBody(plan))
}

func (s *Server) listPlanLessons(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.plans.Lessons(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) schedulePlanLesson(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ClassID string `json:"class_id"`
		Date    string `json:"date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.plans.Schedule(r.Context(), actor, r.PathValue("id"), req.ClassID, req.Date)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) recordPlanLesson(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Record string `json:"record"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := s.plans.RecordLesson(r.Context(), actor, r.PathValue("id"), r.PathValue("lessonId"), req.Record); err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) unschedulePlanLesson(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.plans.Unschedule(r.Context(), actor, r.PathValue("id"), r.PathValue("lessonId")); err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) completePlan(w http.ResponseWriter, r *http.Request) {
	s.planOK(w, r, func(actor campus.Actor, id string) (lessonplan.Plan, error) {
		return s.plans.Complete(r.Context(), actor, id)
	})
}

func (s *Server) adaptPlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Kind string `json:"kind"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	plan, err := s.plans.Adapt(r.Context(), actor, r.PathValue("id"), req.Kind)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, planBody(plan))
}

func (s *Server) sequencePlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Count int `json:"count"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	items, err := s.plans.Sequence(r.Context(), actor, r.PathValue("id"), req.Count)
	if err != nil {
		writePlanError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, planBody(item))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"items": out})
}

func (s *Server) applyPlanAI(w http.ResponseWriter, r *http.Request) {
	s.planOK(w, r, func(actor campus.Actor, id string) (lessonplan.Plan, error) {
		return s.plans.ApplyAI(r.Context(), actor, id, r.PathValue("action"))
	})
}

func (s *Server) exportPlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "markdown"
	}
	body, err := s.plans.Export(r.Context(), actor, r.PathValue("id"), format)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"format": format, "body": body})
}

func (s *Server) planOnboarding(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.plans.Onboarding(r.Context(), actor)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) searchBNCC(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.plans.SearchBNCC(r.Context(), actor, r.URL.Query().Get("q"), r.URL.Query().Get("subject"), r.URL.Query().Get("grade"))
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) clarifyPlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req plans.WizardInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	items, err := s.plans.Clarify(r.Context(), actor, req)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": items})
}

func (s *Server) generatePlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req plans.WizardInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	plan, err := s.plans.Generate(r.Context(), actor, req)
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, planBody(plan))
}

func (s *Server) planAction(w http.ResponseWriter, r *http.Request, fn func(campus.Actor, string) error) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := fn(actor, r.PathValue("id")); err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) planComment(w http.ResponseWriter, r *http.Request, fn func(context.Context, campus.Actor, string, string) error) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Comment string `json:"comment"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := fn(r.Context(), actor, r.PathValue("id"), req.Comment); err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) planCreated(w http.ResponseWriter, r *http.Request, fn func(campus.Actor, string) (lessonplan.Plan, error)) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	plan, err := fn(actor, r.PathValue("id"))
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, planBody(plan))
}

func (s *Server) planOK(w http.ResponseWriter, r *http.Request, fn func(campus.Actor, string) (lessonplan.Plan, error)) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	plan, err := fn(actor, r.PathValue("id"))
	if err != nil {
		writePlanError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, planBody(plan))
}

func planBody(item lessonplan.Plan) map[string]any {
	return map[string]any{
		"id": item.ID, "owner_id": item.OwnerID, "status": item.Status, "origin": item.Origin,
		"version": item.Version, "favorite": item.Favorite, "shared": item.Shared,
		"awaiting_review": item.AwaitingReview, "review_comment": item.ReviewComment,
		"title": item.Info.Title, "subject": item.Info.Subject, "grade": item.Info.Grade,
		"class_ids": item.Info.ClassIDs, "duration_minutes": item.Info.DurationMinutes,
		"content": item.Content, "updated_at": item.UpdatedAt.UTC(),
	}
}

func writePlanError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, plans.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, plans.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, plans.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Não foi possível concluir.")
	case errors.Is(err, plans.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Revise os dados do plano.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
