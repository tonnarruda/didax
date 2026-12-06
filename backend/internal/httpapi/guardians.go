package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	appguardians "github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Portal dos responsáveis (F4-02).

// guardianAllowed são as rotas que o token de responsável alcança, além do
// prefixo /v1/guardian/. Todo o resto responde 403 antes do handler: o papel
// novo não depende de cada serviço lembrar de recusá-lo (revisão LGPD, R6).
var guardianAllowed = map[string]bool{
	"GET /v1/auth/me":   true,
	"GET /v1/me/avatar": true,
}

// GuardianPrefix é o prefixo das rotas do portal.
const GuardianPrefix = "/v1/guardian/"

// GuardianAllows diz se o responsável alcança a rota (exposto para o teste
// que varre todas as rotas).
func GuardianAllows(method, path string) bool {
	return strings.HasPrefix(path, GuardianPrefix) || guardianAllowed[method+" "+path]
}

// guardianGate fecha ao responsável tudo o que não é do portal.
func (s *Server) guardianGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if actorFrom(r.Context()).Role == lessonplan.RoleGuardian && !GuardianAllows(r.Method, r.URL.Path) {
			s.writeError(w, r, lessonplan.Forbidden("o acesso do responsável é só ao portal"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireGuardians(w http.ResponseWriter, r *http.Request) bool {
	if s.guardians == nil {
		s.writeError(w, r, lessonplan.Internal("portal dos responsáveis indisponível", nil))
		return false
	}
	return true
}

func (s *Server) guardiansAdmin(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	out, err := s.guardians.Admin(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) guardiansSaveSettings(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	var in appguardians.SettingsInput
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	out, err := s.guardians.SaveSettings(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) guardiansCreateLink(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	var in appguardians.LinkInput
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	out, err := s.guardians.CreateLink(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// O token do convite só existe nesta resposta.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) guardiansRevokeLink(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	out, err := s.guardians.RevokeLink(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) guardiansReissueInvite(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	out, err := s.guardians.ReissueInvite(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) guardianPortal(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	out, err := s.guardians.Portal(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) guardianReportCard(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	year := 0
	if v := r.URL.Query().Get("year"); v != "" {
		y, err := strconv.Atoi(v)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("ano inválido", lessonplan.FieldError{Field: "year", Reason: "invalid"}))
			return
		}
		year = y
	}
	out, err := s.guardians.ReportCard(r.Context(), actorFrom(r.Context()), r.PathValue("id"), year)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) guardianActivities(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	out, err := s.guardians.Activities(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) guardianGrades(w http.ResponseWriter, r *http.Request) {
	if !s.requireGuardians(w, r) {
		return
	}
	out, err := s.guardians.Grades(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
