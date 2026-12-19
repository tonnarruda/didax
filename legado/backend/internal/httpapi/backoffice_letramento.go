package httpapi

import (
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"net/http"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Letramento por professor no backoffice.

func (s *Server) registerBackofficeLetramento(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/letramento", s.operatorCan(operator.PermOperation, s.boLetramento))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}/letramento/limit", s.operatorCan(operator.PermOperation, s.boSetFluencyLimit))
	mux.HandleFunc("PUT /v1/backoffice/schools/{id}/letramento/teachers", s.operatorCan(operator.PermOperation, s.boSetLetramentoTeachers))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}/letramento/writing", s.operatorCan(operator.PermOperation, s.boSetLiteracyWriting))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/letramento/agreement", s.operatorCan(operator.PermOperation, s.boLiteracyAgreement))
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

type boLiteracyWritingRequest struct {
	Enabled *bool `json:"enabled"`
}

// boSetLiteracyWriting liga ou desliga a feature flag da Produção Textual da
// escola (SPEC-023 D-07). Vale na próxima requisição desta instância; nas
// outras, em até SchoolGateTTL, como a troca de módulos.
func (s *Server) boSetLiteracyWriting(w http.ResponseWriter, r *http.Request) {
	var req boLiteracyWritingRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.Enabled == nil {
		s.writeError(w, r, lessonplan.Invalid("informe se a Produção Textual fica liberada",
			lessonplan.FieldError{Field: "enabled", Reason: "required"}))
		return
	}
	v, err := s.backoffice.SetSchoolLiteracyWriting(r.Context(), r.PathValue("id"), *req.Enabled)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.schoolGate.Invalidate(r.PathValue("id"))
	writeJSON(w, http.StatusOK, toLetramentoView(v))
}

// boLiteracyAgreement: concordância professor × IA da escola (OB-03).
func (s *Server) boLiteracyAgreement(w http.ResponseWriter, r *http.Request) {
	st, err := s.backoffice.LiteracyAgreement(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	by := make([]map[string]any, 0, len(st.ByCriterion))
	for k, c := range st.ByCriterion {
		by = append(by, map[string]any{"key": k, "name": c.Name, "total": c.Total, "agreed": c.Agreed})
	}
	sort.Slice(by, func(i, j int) bool { return by[i]["key"].(string) < by[j]["key"].(string) })
	writeJSON(w, http.StatusOK, map[string]any{"results": st.Results, "revised": st.Revised, "criteria": st.Criteria,
		"agreed": st.Agreed, "rate": st.Rate, "by_criterion": by})
}
