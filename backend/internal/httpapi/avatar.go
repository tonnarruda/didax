package httpapi

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

// getAvatar devolve a foto do próprio usuário (404 quando não há). O front lê
// com fetch + Bearer e mostra via object URL, por isso não há rota pública.
func (s *Server) getAvatar(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		s.writeError(w, r, lessonplan.Internal("foto de perfil indisponível", nil))
		return
	}
	got, err := s.settings.Avatar(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", got.ContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(got.Data)))
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(got.Data)
}

// putAvatar troca a foto. O corpo é a imagem crua (image/jpeg, png ou webp);
// o tipo é conferido pelos bytes, não pelo cabeçalho.
func (s *Server) putAvatar(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		s.writeError(w, r, lessonplan.Internal("foto de perfil indisponível", nil))
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, domainsettings.MaxAvatarBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			s.writeError(w, r, lessonplan.Invalid("a imagem passa de 512 KB",
				lessonplan.FieldError{Field: "avatar", Reason: "too_large"}))
			return
		}
		s.writeError(w, r, lessonplan.Invalid("não foi possível ler a imagem"))
		return
	}
	if _, err := s.settings.SetAvatar(r.Context(), actorFrom(r.Context()), data); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteAvatar(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		s.writeError(w, r, lessonplan.Internal("foto de perfil indisponível", nil))
		return
	}
	if err := s.settings.RemoveAvatar(r.Context(), actorFrom(r.Context())); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
