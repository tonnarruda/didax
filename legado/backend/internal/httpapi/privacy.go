package httpapi

import (
	"encoding/json"
	"net/http"
	"regexp"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Direitos do titular sobre os dados de um aluno (F4-03).

func (s *Server) requirePrivacy(w http.ResponseWriter, r *http.Request) bool {
	if s.privacy == nil {
		s.writeError(w, r, lessonplan.Internal("dados de alunos indisponíveis", nil))
		return false
	}
	return true
}

func (s *Server) privacyCatalog(w http.ResponseWriter, r *http.Request) {
	if !s.requirePrivacy(w, r) {
		return
	}
	got, err := s.privacy.Catalog(actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

var unsafeFilename = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// privacyExport baixa os dados do aluno em JSON (acesso e portabilidade).
func (s *Server) privacyExport(w http.ResponseWriter, r *http.Request) {
	if !s.requirePrivacy(w, r) {
		return
	}
	got, err := s.privacy.Export(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	body, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		s.writeError(w, r, lessonplan.Internal("falha ao montar a exportação", err))
		return
	}
	name := "dados-aluno-" + unsafeFilename.ReplaceAllString(got.Student.ID, "") + "-" + time.Now().Format("2006-01-02") + ".json"
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

type privacyConfirm struct {
	// Confirm é o nome do aluno digitado pela administração.
	Confirm string `json:"confirm"`
}

func (s *Server) privacyAnonymize(w http.ResponseWriter, r *http.Request) {
	if !s.requirePrivacy(w, r) {
		return
	}
	var req privacyConfirm
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	got, err := s.privacy.Anonymize(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Confirm)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) privacyDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requirePrivacy(w, r) {
		return
	}
	var req privacyConfirm
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	got, err := s.privacy.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Confirm)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}
