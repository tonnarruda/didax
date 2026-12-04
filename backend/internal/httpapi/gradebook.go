package httpapi

import (
	"net/http"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

type periodJSON struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type termResponse struct {
	Year          int          `json:"year"`
	Periods       []periodJSON `json:"periods"`
	MinGrade      float64      `json:"min_grade"`
	MinAttendance float64      `json:"min_attendance"`
	// Diagnosis são os critérios do diagnóstico por habilidade (F2-02).
	Diagnosis diagnosis.Criteria `json:"diagnosis"`
	// Custom é falso quando a escola usa o padrão (4 bimestres).
	Custom bool `json:"custom"`
	// CurrentPeriodID é o período de hoje, quando o ano pedido é o atual.
	CurrentPeriodID string `json:"current_period_id,omitempty"`
}

type termRequest struct {
	Periods       []periodJSON `json:"periods"`
	MinGrade      float64      `json:"min_grade"`
	MinAttendance float64      `json:"min_attendance"`
	// Diagnosis ausente mantém os critérios atuais.
	Diagnosis *diagnosis.Criteria `json:"diagnosis,omitempty"`
}

func (s *Server) termResponse(t *term.Term) termResponse {
	out := termResponse{Year: t.Year, MinGrade: t.MinGrade, MinAttendance: t.MinAttendance, Diagnosis: t.Diagnosis.OrDefault(), Custom: t.Custom, Periods: []periodJSON{}}
	for _, p := range t.Periods {
		out.Periods = append(out.Periods, periodJSON{ID: p.ID, Name: p.Name, Start: p.Start, End: p.End})
	}
	if today := s.terms.Today(); today.Year() == t.Year {
		out.CurrentPeriodID = t.PeriodAt(today).ID
	}
	return out
}

func (s *Server) requireTerms(w http.ResponseWriter, r *http.Request) bool {
	if s.terms == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de ano letivo indisponível", nil))
		return false
	}
	return true
}

func (s *Server) getTerm(w http.ResponseWriter, r *http.Request) {
	if !s.requireTerms(w, r) {
		return
	}
	year := 0
	if v := r.URL.Query().Get("year"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("ano inválido", lessonplan.FieldError{Field: "year", Reason: "invalid"}))
			return
		}
		year = n
	}
	got, err := s.terms.Get(r.Context(), actorFrom(r.Context()), year)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.termResponse(got))
}

func (s *Server) putTerm(w http.ResponseWriter, r *http.Request) {
	if !s.requireTerms(w, r) {
		return
	}
	year, err := strconv.Atoi(r.PathValue("year"))
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("ano inválido", lessonplan.FieldError{Field: "year", Reason: "invalid"}))
		return
	}
	var req termRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := terms.UpdateInput{MinGrade: req.MinGrade, MinAttendance: req.MinAttendance, Diagnosis: req.Diagnosis}
	for _, p := range req.Periods {
		in.Periods = append(in.Periods, term.Period{Name: p.Name, Start: p.Start, End: p.End})
	}
	got, err := s.terms.Update(r.Context(), actorFrom(r.Context()), year, in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.termResponse(got))
}

func (s *Server) classGradebook(w http.ResponseWriter, r *http.Request) {
	if s.gradebook == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de boletim indisponível", nil))
		return
	}
	got, err := s.gradebook.ClassPeriod(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("subject"), r.URL.Query().Get("period_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

type closeRequest struct {
	PeriodID string `json:"period_id"`
	Reason   string `json:"reason"`
	// Subject é a disciplina que fecha ou reabre (F1-02).
	Subject string `json:"subject"`
}

func (s *Server) closeGradebook(w http.ResponseWriter, r *http.Request) {
	if s.gradebook == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de boletim indisponível", nil))
		return
	}
	var req closeRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	got, err := s.gradebook.Close(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Subject, req.PeriodID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) reopenGradebook(w http.ResponseWriter, r *http.Request) {
	if s.gradebook == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de boletim indisponível", nil))
		return
	}
	var req closeRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	got, err := s.gradebook.Reopen(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Subject, req.PeriodID, req.Reason)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) studentReportCard(w http.ResponseWriter, r *http.Request) {
	if s.gradebook == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de boletim indisponível", nil))
		return
	}
	year := 0
	if v := r.URL.Query().Get("year"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("ano inválido", lessonplan.FieldError{Field: "year", Reason: "invalid"}))
			return
		}
		year = n
	}
	got, err := s.gradebook.StudentReport(r.Context(), actorFrom(r.Context()), year)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}
