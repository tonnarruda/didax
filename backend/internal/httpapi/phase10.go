package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
)

func (s *Server) routePhase10() {
	if s.reports != nil {
		s.mux.HandleFunc("GET /v1/reports/summary", s.reportSummary)
		s.mux.HandleFunc("GET /v1/reports/summary/export", s.reportExport)
		s.mux.HandleFunc("GET /v1/reports/bncc-coverage", s.reportCoverage)
		s.mux.HandleFunc("GET /v1/analytics/management", s.reportManagement)
		s.mux.HandleFunc("GET /v1/diagnosis", s.getDiagnosis)
		s.mux.HandleFunc("GET /v1/diagnosis/attention", s.getDiagnosisAttention)
		s.mux.HandleFunc("POST /v1/diagnosis/recovery", s.generateRecovery)
		s.mux.HandleFunc("GET /v1/aluno/boletim", s.studentReportCard)
	}
	if s.interventions != nil {
		s.mux.HandleFunc("GET /v1/interventions", s.listInterventions)
		s.mux.HandleFunc("POST /v1/interventions", s.createIntervention)
		s.mux.HandleFunc("GET /v1/interventions/{id}", s.getIntervention)
		s.mux.HandleFunc("PATCH /v1/interventions/{id}", s.updateIntervention)
		s.mux.HandleFunc("POST /v1/interventions/{id}/activities", s.linkInterventionActivity)
		s.mux.HandleFunc("DELETE /v1/interventions/{id}/activities/{assessmentId}", s.unlinkInterventionActivity)
	}
}

func reportFilter(r *http.Request) reports.Filter {
	return reports.Filter{ClassID: r.URL.Query().Get("class_id"), Subject: r.URL.Query().Get("subject"), StudentID: r.URL.Query().Get("student_id")}
}

func (s *Server) reportSummary(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.reports.Summary(r.Context(), actor, reportFilter(r))
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) reportExport(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.reports.Export(r.Context(), actor, reportFilter(r))
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="relatorio.txt"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(got))
}

func (s *Server) reportCoverage(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	bimester, _ := strconv.Atoi(r.URL.Query().Get("bimester"))
	got, err := s.reports.Coverage(r.Context(), actor, year, bimester)
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) reportManagement(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.reports.Management(r.Context(), actor)
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) getDiagnosis(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.reports.Diagnosis(r.Context(), actor, reportFilter(r))
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) getDiagnosisAttention(w http.ResponseWriter, r *http.Request) {
	s.getDiagnosis(w, r)
}

func (s *Server) generateRecovery(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ClassID   string `json:"class_id"`
		SkillCode string `json:"skill_code"`
		Subject   string `json:"subject"`
		Grade     string `json:"grade"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.reports.Recovery(r.Context(), actor, reports.RecoveryInput{ClassID: req.ClassID, SkillCode: req.SkillCode, Subject: req.Subject, Grade: req.Grade})
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": item.ID, "title": item.Title, "status": item.Status})
}

func (s *Server) studentReportCard(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	got, err := s.reports.ReportCard(r.Context(), actor, year)
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func interventionBody(item intervention.Intervention) map[string]any {
	return map[string]any{
		"id": item.ID, "class_id": item.ClassID, "subject": item.Subject, "title": item.Title,
		"skill_codes": item.SkillCodes, "student_ids": item.StudentIDs, "activity_ids": item.ActivityIDs,
		"notes": item.Notes, "status": item.Status, "created_at": item.CreatedAt, "updated_at": item.UpdatedAt,
	}
}

func (s *Server) listInterventions(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	status := intervention.Status(strings.TrimSpace(r.URL.Query().Get("status")))
	if status == "todas" {
		status = ""
	}
	items, err := s.interventions.List(r.Context(), actor, interventions.Filter{Status: status, ClassID: r.URL.Query().Get("class_id")})
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, interventionBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) createIntervention(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ClassID    string   `json:"class_id"`
		Subject    string   `json:"subject"`
		Title      string   `json:"title"`
		Notes      string   `json:"notes"`
		SkillCodes []string `json:"skill_codes"`
		StudentIDs []string `json:"student_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.interventions.Create(r.Context(), actor, interventions.CreateInput{
		ClassID: req.ClassID, Subject: req.Subject, Title: req.Title, Notes: req.Notes, SkillCodes: req.SkillCodes, StudentIDs: req.StudentIDs,
	})
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, interventionBody(item))
}

func (s *Server) getIntervention(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.interventions.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, interventionBody(item))
}

func (s *Server) updateIntervention(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Title  *string              `json:"title"`
		Notes  *string              `json:"notes"`
		Status *intervention.Status `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.interventions.Update(r.Context(), actor, r.PathValue("id"), interventions.Patch{Title: req.Title, Notes: req.Notes, Status: req.Status})
	if err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, interventionBody(item))
}

func (s *Server) linkInterventionActivity(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		AssessmentID string `json:"assessment_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.interventions.LinkActivity(r.Context(), actor, r.PathValue("id"), req.AssessmentID); err != nil {
		writePhase10Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) unlinkInterventionActivity(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.interventions.UnlinkActivity(r.Context(), actor, r.PathValue("id"), r.PathValue("assessmentId")); err != nil {
		writePhase10Error(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writePhase10Error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, reports.ErrForbidden), errors.Is(err, interventions.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, reports.ErrNotFound), errors.Is(err, interventions.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, reports.ErrValidation), errors.Is(err, interventions.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Dados inválidos.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
