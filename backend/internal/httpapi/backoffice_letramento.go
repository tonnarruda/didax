package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Letramento por professor no backoffice.

func (s *Server) registerBackofficeLetramento(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/letramento", s.operatorOnly(s.boLetramento))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}/letramento/limit", s.operatorOnly(s.boSetFluencyLimit))
	mux.HandleFunc("PUT /v1/backoffice/schools/{id}/letramento/teachers", s.operatorOnly(s.boSetLetramentoTeachers))
}

func (s *Server) boLetramento(w http.ResponseWriter, r *http.Request) {
	v, err := s.backoffice.SchoolLetramento(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLetramentoView(v))
}

type boFluencyLimitRequest struct {
	FluencyLimit *int `json:"fluency_limit"`
}

func (s *Server) boSetFluencyLimit(w http.ResponseWriter, r *http.Request) {
	var req boFluencyLimitRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.FluencyLimit == nil {
		s.writeError(w, r, lessonplan.Invalid("informe quantos professores têm o Letramento (0 = todos)",
			lessonplan.FieldError{Field: "fluency_limit", Reason: "required"}))
		return
	}
	v, err := s.backoffice.SetSchoolFluencyLimit(r.Context(), r.PathValue("id"), *req.FluencyLimit)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLetramentoView(v))
}

func (s *Server) boSetLetramentoTeachers(w http.ResponseWriter, r *http.Request) {
	var req letramentoTeachersRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.SetSchoolLetramentoTeachers(r.Context(), r.PathValue("id"), req.TeacherIDs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLetramentoView(v))
}
