package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

type answerRequest struct {
	ItemIndex int    `json:"item_index"`
	Text      string `json:"text"`
}
type submissionRequest struct {
	AssessmentID string          `json:"assessment_id"`
	ClassID      string          `json:"class_id"`
	StudentID    string          `json:"student_id"`
	StudentName  string          `json:"student_name"`
	Answers      []answerRequest `json:"answers"`
}
type gradeRequest struct {
	Score    float64 `json:"score"`
	Feedback string  `json:"feedback"`
}

func answers(values []answerRequest) []correction.Answer {
	out := make([]correction.Answer, 0, len(values))
	for _, v := range values {
		out = append(out, correction.Answer{ItemIndex: v.ItemIndex, Text: v.Text})
	}
	return out
}
func submissionResponse(v *correction.Submission) map[string]any {
	return map[string]any{"id": v.ID, "assessment_id": v.AssessmentID, "class_id": v.ClassID, "student_id": v.StudentID, "student_name": v.StudentName, "answers": v.Answers, "score": v.Score, "feedback": v.Feedback, "status": v.Status, "created_at": v.CreatedAt.UTC().Format(timeRFC3339), "updated_at": v.UpdatedAt.UTC().Format(timeRFC3339)}
}
func (s *Server) requireCorrections(w http.ResponseWriter, r *http.Request) bool {
	if s.corrections == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de correções indisponível", nil))
		return false
	}
	return true
}
func (s *Server) createCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	var req submissionRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.corrections.Create(r.Context(), actorFrom(r.Context()), correction.Input{AssessmentID: req.AssessmentID, ClassID: req.ClassID, StudentID: req.StudentID, StudentName: req.StudentName, Answers: answers(req.Answers)})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, submissionResponse(v))
}
func (s *Server) listCorrections(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	v, err := s.corrections.List(r.Context(), actorFrom(r.Context()), corrections.ListFilter{AssessmentID: r.URL.Query().Get("assessment_id"), ClassID: r.URL.Query().Get("class_id"), StudentID: r.URL.Query().Get("student_id"), Status: correction.Status(r.URL.Query().Get("status"))})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(v))
	for _, x := range v {
		items = append(items, submissionResponse(x))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
func (s *Server) getCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	v, err := s.corrections.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, submissionResponse(v))
}
func (s *Server) gradeCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	var req gradeRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.corrections.Grade(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Score, req.Feedback)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, submissionResponse(v))
}

func (s *Server) autoGradeCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	v, err := s.corrections.AutoGrade(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, submissionResponse(v))
}
func (s *Server) suggestCorrectionFeedback(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	feedback, err := s.corrections.SuggestFeedback(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"feedback": feedback})
}
