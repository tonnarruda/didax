package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Fila de revisão e conferência por amostragem da Fluência Leitora.

type readingQueueJSON struct {
	AttemptID   string    `json:"attempt_id"`
	ActivityID  string    `json:"activity_id"`
	Title       string    `json:"title"`
	StudentName string    `json:"student_name"`
	ClassName   string    `json:"class_name"`
	NeedsReview bool      `json:"needs_review"`
	Reasons     []string  `json:"reasons"`
	Since       time.Time `json:"waiting_since"`
	State       string    `json:"state,omitempty"`
}

func toReadingQueueJSON(items []literacy.QueueItem) []readingQueueJSON {
	out := make([]readingQueueJSON, 0, len(items))
	for _, it := range items {
		t := it.Attempt
		out = append(out, readingQueueJSON{AttemptID: t.ID, ActivityID: t.ActivityID, Title: it.Title, StudentName: t.StudentName, ClassName: it.ClassName,
			NeedsReview: t.NeedsReview, Reasons: it.Reasons, Since: it.Since, State: string(it.State)})
	}
	return out
}

type readingDrawJSON struct {
	Number   int               `json:"number"`
	At       time.Time         `json:"at"`
	Percent  int               `json:"percent"`
	Universe int               `json:"universe"`
	Chosen   int               `json:"chosen"`
	By       string            `json:"by,omitempty"`
	Seed     string            `json:"seed,omitempty"`
	Verified *bool             `json:"reproduced,omitempty"`
	Classes  []sampleClassJSON `json:"classes,omitempty"`
}

type sampleClassJSON struct {
	ClassID  string   `json:"class_id"`
	Universe []string `json:"universe"`
	Chosen   []string `json:"chosen"`
}

func toReadingDrawJSON(d *lit.ReadingDraw, detail bool) readingDrawJSON {
	out := readingDrawJSON{Number: d.Number, At: d.At, Percent: d.Percent}
	out.Universe, out.Chosen = d.Size()
	if !detail {
		return out
	}
	ok := d.Reproduces()
	out.By, out.Seed, out.Verified = d.By, d.Seed, &ok
	for _, c := range d.Classes {
		cj := sampleClassJSON{ClassID: c.ClassID, Chosen: c.Chosen}
		for _, e := range c.Universe {
			cj.Universe = append(cj.Universe, e.AttemptID)
		}
		out.Classes = append(out.Classes, cj)
	}
	return out
}

func (s *Server) readingQueue(w http.ResponseWriter, r *http.Request) {
	items, err := s.literacy.ReadingQueue(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": toReadingQueueJSON(items)})
}

func (s *Server) readingSample(w http.ResponseWriter, r *http.Request) {
	v, err := s.literacy.ReadingSample(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	draws := make([]readingDrawJSON, 0, len(v.Draws))
	for _, d := range v.Draws {
		draws = append(draws, toReadingDrawJSON(d, false))
	}
	writeJSON(w, http.StatusOK, map[string]any{"percent": lit.SamplePercent, "undrawn": v.Undrawn, "done": v.Done, "expired": v.Expired, "dropped": v.Dropped, "can_manage": v.CanManage,
		"items": toReadingQueueJSON(v.Items), "draws": draws})
}

func (s *Server) drawReadingSample(w http.ResponseWriter, r *http.Request) {
	d, err := s.literacy.DrawReadingSample(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toReadingDrawJSON(d, true))
}

func (s *Server) readingDraw(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.PathValue("number")) // inválido vira 0: não encontrado
	d, err := s.literacy.ReadingDraw(r.Context(), actorFrom(r.Context()), n)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toReadingDrawJSON(d, true))
}

func (s *Server) checkReadingSample(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OK   bool   `json:"ok"`
		Note string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.CheckReadingSample(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.OK, req.Note)
	s.writeReadingAttempt(w, r, t, err)
}
