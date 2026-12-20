package calevent_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
)

func TestNew(t *testing.T) {
	start := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		title string
		kind  calevent.Kind
		start time.Time
		end   time.Time
		ok    bool
	}{
		{name: "válido", title: "Aula", kind: calevent.KindClass, start: start, end: start.Add(time.Hour), ok: true},
		{name: "título obrigatório", kind: calevent.KindClass, start: start, end: start.Add(time.Hour)},
		{name: "tipo inválido", title: "Evento", kind: "outro", start: start, end: start.Add(time.Hour)},
		{name: "fim antes do início", title: "Evento", kind: calevent.KindMeeting, start: start, end: start},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := calevent.New("evt_1", "sch_1", "usr_1", tc.title, tc.kind, tc.start, tc.end, "", "", "", start)
			if tc.ok && err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("esperava recusa")
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	start := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	event, err := calevent.New("evt_1", "sch_1", "usr_1", "Aula", calevent.KindClass, start, start.Add(time.Hour), "", "", "", start)
	if err != nil {
		t.Fatal(err)
	}
	title := "Avaliação"
	kind := calevent.KindAssessment
	if err := event.Update(calevent.Patch{Title: &title, Kind: &kind}, start.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if event.Title != "Avaliação" || event.Kind != calevent.KindAssessment {
		t.Fatalf("evento = %+v", event)
	}
}
