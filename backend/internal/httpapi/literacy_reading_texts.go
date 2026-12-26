package httpapi

import (
	"context"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// libraryTextJSON é o texto na biblioteca, com o que a pessoa pode fazer nele.
type libraryTextJSON struct {
	readingTextJSON
	Archived bool `json:"archived"`
	Used     bool `json:"used"` // já tem avaliação: o conteúdo não muda
	Editable bool `json:"editable"`
}

func toLibraryTextJSON(actor lessonplan.Actor, t *lit.ReadingText, used bool) libraryTextJSON {
	return libraryTextJSON{readingTextJSON: toReadingTextJSON(t), Archived: t.ArchivedAt != nil, Used: used, Editable: literacy.CanChangeReadingText(actor, t)}
}

func (s *Server) listReadingTexts(w http.ResponseWriter, r *http.Request) {
	q, actor := r.URL.Query(), actorFrom(r.Context())
	list, err := s.literacy.ListReadingTexts(r.Context(), actor, ports.ReadingTextFilter{Grade: lit.Grade(q.Get("grade")), Query: q.Get("q"), Archived: q.Get("archived") == "true"})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	used, err := s.literacy.UsedReadingTexts(r.Context(), actor)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]libraryTextJSON, 0, len(list))
	for _, t := range list {
		items = append(items, toLibraryTextJSON(actor, t, used[t.ID]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func readingTextInput(r *http.Request) (lit.ReadingTextInput, error) {
	var req struct {
		Title, Content, Author, Source, Difficulty, Genre, Grade string
	}
	err := decodeJSON(r, &req)
	return lit.ReadingTextInput{Title: req.Title, Content: req.Content, Author: req.Author, Source: req.Source, Difficulty: req.Difficulty,
		Genre: lit.Genre(req.Genre), Grade: lit.Grade(req.Grade)}, err
}

func (s *Server) createReadingText(w http.ResponseWriter, r *http.Request) {
	in, err := readingTextInput(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.CreateReadingText(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toLibraryTextJSON(actorFrom(r.Context()), t, false))
}

func (s *Server) updateReadingText(w http.ResponseWriter, r *http.Request) {
	in, err := readingTextInput(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.changeReadingText(w, r, func(ctx context.Context, a lessonplan.Actor, id string) (*lit.ReadingText, error) {
		return s.literacy.UpdateReadingText(ctx, a, id, in)
	})
}

func (s *Server) archiveReadingText(w http.ResponseWriter, r *http.Request) {
	s.changeReadingText(w, r, s.literacy.ArchiveReadingText)
}

func (s *Server) restoreReadingText(w http.ResponseWriter, r *http.Request) {
	s.changeReadingText(w, r, s.literacy.RestoreReadingText)
}

func (s *Server) changeReadingText(w http.ResponseWriter, r *http.Request, change func(context.Context, lessonplan.Actor, string) (*lit.ReadingText, error)) {
	actor := actorFrom(r.Context())
	t, err := change(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	used, err := s.literacy.UsedReadingTexts(r.Context(), actor)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLibraryTextJSON(actor, t, used[t.ID]))
}
