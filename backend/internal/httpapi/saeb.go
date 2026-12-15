package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/saeb"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SetSaebCatalog liga a busca de descritores do Saeb (SPEC-022 SA-01). Sem
// catálogo, a busca devolve lista vazia.
func (s *Server) SetSaebCatalog(cat *saeb.Catalog) *Server {
	s.saeb = cat
	return s
}

// saebDescriptorResponse é o descritor para o seletor e para o tooltip.
type saebDescriptorResponse struct {
	Code          string   `json:"code"`
	Description   string   `json:"description"`
	Grade         int      `json:"grade"`
	Component     string   `json:"component"`
	ComponentName string   `json:"component_name"`
	KnowledgeAxis string   `json:"knowledge_axis"`
	CognitiveAxis string   `json:"cognitive_axis,omitempty"`
	Examples      []string `json:"examples,omitempty"`
	// OfficialCode: só Matemática tem código do Inep; nas outras áreas o
	// código é do Didax, derivado da posição na matriz.
	OfficialCode bool `json:"official_code"`
}

func newSaebDescriptorResponse(d saeb.Descriptor) saebDescriptorResponse {
	return saebDescriptorResponse{
		Code: d.Code, Description: d.Description, Grade: d.Grade,
		Component: d.Component, ComponentName: d.ComponentName,
		KnowledgeAxis: d.KnowledgeAxis, CognitiveAxis: d.CognitiveAxis,
		Examples: d.Examples, OfficialCode: d.OfficialCode,
	}
}

// searchSaeb: codes=5N1.1,9LP-L.R1 devolve os descritores pedidos (tooltip);
// sem codes, busca por q, subject e grade. A série vira o ano da matriz que a
// cobre (4º ano → matriz do 5º).
func (s *Server) searchSaeb(w http.ResponseWriter, r *http.Request) {
	items := []saebDescriptorResponse{}
	if s.saeb == nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
		return
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("codes")); raw != "" {
		codes := strings.Split(raw, ",")
		if len(codes) > 100 {
			s.writeError(w, r, lessonplan.Invalid("no máximo 100 códigos",
				lessonplan.FieldError{Field: "codes", Reason: "too_many"}))
			return
		}
		seen := map[string]bool{}
		for _, code := range codes {
			d, ok := s.saeb.Lookup(code)
			if !ok || seen[d.Code] {
				continue
			}
			seen[d.Code] = true
			items = append(items, newSaebDescriptorResponse(d))
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
		return
	}
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 200 {
			s.writeError(w, r, lessonplan.Invalid("limite inválido",
				lessonplan.FieldError{Field: "limit", Reason: "invalid"}))
			return
		}
		limit = n
	}
	found := s.saeb.Search(saeb.Query{
		Q:       strings.TrimSpace(r.URL.Query().Get("q")),
		Subject: strings.TrimSpace(r.URL.Query().Get("subject")),
		Grade:   strings.TrimSpace(r.URL.Query().Get("grade")),
		Limit:   limit,
	})
	for _, d := range found {
		items = append(items, newSaebDescriptorResponse(d))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// assessmentSaebResults devolve o resultado da avaliação por descritor do
// Saeb (SPEC-022 SA-03); class_id opcional restringe a uma turma.
func (s *Server) assessmentSaebResults(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de relatórios indisponível", nil))
		return
	}
	result, err := s.reports.AssessmentSaeb(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
