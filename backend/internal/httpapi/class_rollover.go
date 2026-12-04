package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Virada do ano letivo (F1-18): só a administração.

// rolloverPreview: GET /v1/school/rollover?from_year=2026.
func (s *Server) rolloverPreview(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	from := s.classes.CurrentYear()
	if v := strings.TrimSpace(r.URL.Query().Get("from_year")); v != "" {
		y, err := strconv.Atoi(v)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("ano de origem inválido", lessonplan.FieldError{Field: "from_year", Reason: "invalid"}))
			return
		}
		from = y
	}
	plan, err := s.classes.RolloverPreview(r.Context(), actorFrom(r.Context()), from)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

type rolloverRequest struct {
	FromYear int `json:"from_year"`
	Classes  []struct {
		ClassID string `json:"class_id"`
		Name    string `json:"name"`
		Grade   string `json:"grade"`
	} `json:"classes"`
	CopyTeachers     bool `json:"copy_teachers"`
	CopyCoordinators bool `json:"copy_coordinators"`
	CopyStudents     bool `json:"copy_students"`
	EndOld           bool `json:"end_old"`
}

// rollover: POST /v1/school/rollover.
func (s *Server) rollover(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req rolloverRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := classes.RolloverInput{
		FromYear: req.FromYear, EndOld: req.EndOld,
		Copy: classroom.PromoteOptions{Teachers: req.CopyTeachers, Coordinators: req.CopyCoordinators, Students: req.CopyStudents},
	}
	for _, c := range req.Classes {
		in.Classes = append(in.Classes, classes.RolloverClass{ClassID: c.ClassID, Name: c.Name, Grade: c.Grade})
	}
	res, err := s.classes.Rollover(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	names := s.classes.TeacherNames(r.Context(), res.Created...)
	created := make([]classResponse, 0, len(res.Created))
	for _, c := range res.Created {
		created = append(created, s.classOut(r, c, names))
	}
	ended := make([]string, 0, len(res.Ended))
	for _, c := range res.Ended {
		ended = append(ended, c.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"created": created, "ended": ended})
}
