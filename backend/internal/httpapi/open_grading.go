package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Correção de discursiva por questão, para a turma inteira (PRD
// correcao-discursiva-por-questao, P3, RF-01 a RF-03 e RF-10).

func openStudentsJSON(list []corrections.OpenStudent) []map[string]any {
	out := make([]map[string]any, 0, len(list))
	for _, st := range list {
		out = append(out, map[string]any{
			"submission_id": st.SubmissionID, "student_name": st.StudentName,
			"graded": st.Graded, "reviewed": st.Reviewed,
		})
	}
	return out
}

func openEstimateJSON(e corrections.OpenEstimate, weight int) map[string]any {
	return map[string]any{
		"answers": e.Answers, "groups": e.Groups, "suggested": e.Suggested,
		"cached": e.Cached, "new": e.New, "blocks": e.Blocks, "credits": e.Blocks * weight,
	}
}

func openJobJSON(j *opengrade.Job) map[string]any {
	if j == nil {
		return nil
	}
	out := map[string]any{
		"id": j.ID, "status": j.Status, "created_at": j.CreatedAt.Format(time.RFC3339),
		"failed_units": j.FailedUnits(), "units": j.TotalUnits(), "error": j.Error,
	}
	if !j.FinishedAt.IsZero() {
		out["finished_at"] = j.FinishedAt.Format(time.RFC3339)
	}
	return out
}

// openGradeWeight é o peso por bloco em vigor, para a estimativa em créditos.
func (s *Server) openGradeWeight(r *http.Request) int {
	if s.credits == nil {
		return 1
	}
	t, err := s.credits.CurrentWeights(r.Context())
	if err != nil {
		return 1
	}
	if w, ok := t.Weight(usage.FeatureOpenGradeBatch); ok {
		return w
	}
	return 1
}

func (s *Server) openAnswersJSON(r *http.Request, v *corrections.OpenAnswersView) map[string]any {
	weight := s.openGradeWeight(r)
	questions := make([]map[string]any, 0, len(v.Questions))
	for _, q := range v.Questions {
		groups := make([]map[string]any, 0, len(q.Groups))
		for _, g := range q.Groups {
			groups = append(groups, map[string]any{
				"key": g.Key, "text": g.Text, "students": openStudentsJSON(g.Students),
				"points": g.Points, "comment": g.Comment, "source": g.Source, "cache": g.Cache,
				"reviewed": g.Reviewed, "mixed": g.Mixed, "stored": g.Stored,
			})
		}
		questions = append(questions, map[string]any{
			"item_index": q.ItemIndex, "prompt": q.Prompt, "answer": q.Answer, "max": q.Max,
			"groups": groups, "blank": openStudentsJSON(q.Blank), "concluded": q.Concluded,
			"estimate": openEstimateJSON(q.Estimate, weight),
		})
	}
	return map[string]any{
		"assessment_id": v.AssessmentID, "class_id": v.ClassID, "title": v.Title, "can_manage": v.CanManage,
		"submissions": v.Submissions, "excluded": v.Excluded, "questions": questions,
		"estimate": openEstimateJSON(v.Estimate, weight), "job": openJobJSON(v.Job),
	}
}

func (s *Server) openAnswers(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	v, err := s.corrections.OpenAnswers(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.openAnswersJSON(r, v))
}

type openGradeAIRequest struct {
	ClassID     string `json:"class_id"`
	ItemIndexes []int  `json:"item_indexes"`
	// Mode: "now" (padrão) corrige na hora; "background" envia à fila de
	// lote, pela metade do preço (RN-P3-29).
	Mode string `json:"mode"`
}

// openGradesAI corrige a turma com IA (RF-02). Cobra só os blocos das
// respostas novas; o que sai do cache não cobra (RN-P3-16). A parte que
// falha devolve os blocos dela (RN-P3-28).
func (s *Server) openGradesAI(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	var req openGradeAIRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "now"
	}
	if mode != "now" && mode != "background" {
		s.writeError(w, r, lessonplan.Invalid("modo inválido", lessonplan.FieldError{Field: "mode", Reason: "invalid"}))
		return
	}
	actor := actorFrom(r.Context())
	plan, err := s.corrections.PlanOpenAI(r.Context(), actor, r.PathValue("id"), req.ClassID, req.ItemIndexes)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	charged := 0
	if plan.Blocks > 0 {
		var ok bool
		if r, ok = s.chargeAI(w, r, actor, usage.FeatureOpenGradeBatch, plan.Blocks); !ok {
			return
		}
		if c, has := r.Context().Value(chargeKey{}).(*aiCharge); has {
			charged = c.res.Credits
		}
	}
	out := map[string]any{"mode": mode, "blocks": plan.Blocks, "credits": charged}
	if mode == "background" && plan.Blocks > 0 {
		charge := corrections.OpenCharge{}
		if c, has := r.Context().Value(chargeKey{}).(*aiCharge); has {
			charge = corrections.OpenCharge{Key: c.res.Key, Credits: c.res.Credits, UnitWeight: c.res.UnitWeight}
		}
		run, job, err := s.corrections.StartOpenAIJob(r.Context(), plan, charge)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		out["from_cache"], out["job"] = run.FromCache, openJobJSON(job)
		writeJSON(w, http.StatusAccepted, out)
		return
	}
	run, err := s.corrections.RunOpenAI(r.Context(), plan)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	failures := make([]map[string]any, 0, len(run.Failures))
	for _, f := range run.Failures {
		s.refundUnits(r, f.Units, "q"+strconv.Itoa(f.ItemIndex))
		failures = append(failures, map[string]any{"item_index": f.ItemIndex, "units": f.Units, "message": f.Message})
	}
	if len(run.Failures) > 0 {
		markCreditsChanged(w)
	}
	out["from_cache"], out["from_ai"], out["manual"] = run.FromCache, run.FromAI, run.Manual
	out["failures"], out["locked"] = failures, nonNilStrings(run.Locked)
	writeJSON(w, http.StatusOK, out)
}

type concludeRequest struct {
	ClassID       string `json:"class_id"`
	ItemIndex     *int   `json:"item_index"`
	ConfirmGraded bool   `json:"confirm_graded"`
	Grades        []struct {
		SubmissionIDs []string `json:"submission_ids"`
		Points        *float64 `json:"points"`
		Comment       string   `json:"comment"`
		Accepted      bool     `json:"accepted"`
	} `json:"grades"`
}

// concludeOpenGrades conclui uma questão para a turma (RF-03).
func (s *Server) concludeOpenGrades(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	var req concludeRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.ItemIndex == nil {
		s.writeError(w, r, lessonplan.Invalid("questão obrigatória", lessonplan.FieldError{Field: "item_index", Reason: "required"}))
		return
	}
	in := corrections.ConcludeInput{ClassID: req.ClassID, ItemIndex: *req.ItemIndex, ConfirmGraded: req.ConfirmGraded}
	for i, g := range req.Grades {
		if g.Points == nil {
			s.writeError(w, r, lessonplan.Invalid("nota obrigatória", lessonplan.FieldError{Field: "grades[" + strconv.Itoa(i) + "].points", Reason: "required"}))
			return
		}
		in.Grades = append(in.Grades, corrections.GroupGrade{SubmissionIDs: g.SubmissionIDs, Points: *g.Points, Comment: g.Comment, Accepted: g.Accepted})
	}
	res, err := s.corrections.ConcludeQuestion(r.Context(), actorFrom(r.Context()), r.PathValue("id"), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": res.Saved, "finalized": res.Finalized, "locked": nonNilStrings(res.Locked)})
}

// assessmentCorrection é a lista de alunos da tela única de correção (PRD
// correcao-unificada, RF-U02), com os contadores do topo.
func (s *Server) assessmentCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	rows, err := s.corrections.Roster(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	counts := map[string]int{"students": len(rows)}
	students := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		counts[row.Status]++
		if row.Status != corrections.RosterMissing {
			counts["received"]++
		}
		students = append(students, map[string]any{
			"student_id": row.StudentID, "student_name": row.StudentName, "status": row.Status,
			"submission_id": row.SubmissionID, "score": row.Score, "origin": row.Origin, "open_to_review": row.OpenToReview,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"students": students, "counts": counts})
}
