package calevent_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNew(t *testing.T) {
	start := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		title string
		kind  calevent.Kind
		start time.Time
		end   time.Time
		code  lessonplan.Code
	}{
		{name: "válido", title: "Aula", kind: calevent.KindClass, start: start, end: start.Add(time.Hour)},
		{name: "título obrigatório", kind: calevent.KindClass, start: start, end: start.Add(time.Hour), code: lessonplan.CodeValidation},
		{name: "tipo inválido", title: "Evento", kind: "outro", start: start, end: start.Add(time.Hour), code: lessonplan.CodeValidation},
		{name: "fim antes do início", title: "Evento", kind: calevent.KindMeeting, start: start, end: start, code: lessonplan.CodeValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := calevent.New("evt_1", "sch_1", "usr_1", tc.title, tc.kind, tc.start, tc.end, "", "", "", start)
			if lessonplan.CodeOf(err) != tc.code && !(err == nil && tc.code == "") {
				t.Fatalf("código = %q, erro = %v", lessonplan.CodeOf(err), err)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	start := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	event, _ := calevent.New("evt_1", "sch_1", "usr_1", "Aula", calevent.KindClass, start, start.Add(time.Hour), "", "", "", start)
	title := "Avaliação"
	kind := calevent.KindAssessment
	if err := event.Update(calevent.Patch{Title: &title, Kind: &kind}, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if event.Title != title || event.Kind != kind {
		t.Fatalf("evento não atualizado: %+v", event)
	}
}

func TestUpdateRejectsInvalidEnd(t *testing.T) {
	start := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	event, _ := calevent.New("evt_1", "sch_1", "usr_1", "Aula", calevent.KindClass, start, start.Add(time.Hour), "", "", "", start)
	badEnd := start
	if err := event.Update(calevent.Patch{EndsAt: &badEnd}, start.Add(time.Hour)); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestUpdateAllOptionalFields(t *testing.T) {
	start := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	event, _ := calevent.New("evt_1", "sch_1", "usr_1", "Aula", calevent.KindClass, start, start.Add(time.Hour), "", "", "", start)
	newStart := start.Add(30 * time.Minute)
	newEnd := start.Add(2 * time.Hour)
	classID := "cls_1"
	refType := "plan"
	refID := "p_1"
	if err := event.Update(calevent.Patch{
		StartsAt: &newStart, EndsAt: &newEnd, ClassID: &classID, RefType: &refType, RefID: &refID,
	}, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if event.ClassID != classID || event.RefID != refID {
		t.Fatalf("Update() = %+v", event)
	}
}
