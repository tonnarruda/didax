package httpapi

import (
	"net/http"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// boAIQuality devolve os indicadores de qualidade da IA (F2-10): aprovação,
// edição antes de publicar, uso efetivo, falha e custo por funcionalidade.
// ?days=7|30|90 (padrão 30).
func (s *Server) boAIQuality(w http.ResponseWriter, r *http.Request) {
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("período inválido", lessonplan.FieldError{Field: "days", Reason: "enum"}))
			return
		}
		days = n
	}
	q, err := s.backoffice.AIQuality(r.Context(), days)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, q)
}
