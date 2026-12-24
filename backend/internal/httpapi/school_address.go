package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SchoolURLSlug é o trecho do modelo de endereço trocado pelo slug da escola.
const SchoolURLSlug = "{slug}"

// SetSchoolURLTemplate define o endereço de cada escola, com {slug} no lugar
// do nome (https://{slug}-didax.app-edu.workers.dev). Vazio: todas usam a
// APP_BASE_URL e a sessão não diz endereço nenhum.
func (s *Server) SetSchoolURLTemplate(raw string) *Server {
	s.schoolURLTemplate = strings.TrimRight(strings.TrimSpace(raw), "/")
	return s
}

// schoolURL é o endereço da escola; vazio sem modelo configurado.
func (s *Server) schoolURL(ctx context.Context, schoolID string) string {
	if s.schoolURLTemplate != "" && s.schoolGate != nil && schoolID != "" {
		if sc, err := s.schoolGate.School(ctx, schoolID); err == nil {
			return s.slugURL(sc.URLSlug())
		}
	}
	return s.slugURL(school.Slug(schoolID))
}

func (s *Server) slugURL(slug string) string {
	if s.schoolURLTemplate == "" || slug == "" {
		return ""
	}
	return strings.ReplaceAll(s.schoolURLTemplate, SchoolURLSlug, slug)
}

// schoolBase é a base dos links de uma escola: o endereço dela ou, sem modelo,
// a base geral.
func (s *Server) schoolBase(ctx context.Context, base, schoolID string) string {
	if own := s.schoolURL(ctx, schoolID); own != "" {
		return own
	}
	return base
}

// schoolBySlug é GET /v1/schools/by-slug/{slug}: o nome da escola para a tela
// de login do endereço dela. É público (antes do login), por isso devolve só o
// nome.
func (s *Server) schoolBySlug(w http.ResponseWriter, r *http.Request) {
	if s.schoolGate == nil {
		s.writeError(w, r, lessonplan.Internal("cadastro de escolas indisponível", nil))
		return
	}
	slug := r.PathValue("slug")
	sc, err := s.schoolGate.School(r.Context(), "sch_"+slug)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound || (err == nil && sc.URLSlug() != slug) {
		// O slug não é o ID: a escola tem endereço próprio, ou o ID tem "_".
		var all []*school.School
		if all, err = s.schoolGate.schools.ListSchools(r.Context()); err == nil {
			err = lessonplan.NotFound("escola não encontrada")
			for _, one := range all {
				if one.URLSlug() == slug {
					sc, err = one, nil
					break
				}
			}
		}
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]string{"name": sc.Name})
}
