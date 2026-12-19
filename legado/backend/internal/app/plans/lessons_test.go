package plans_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// addClass grava uma turma do dono dado, com a grade informada.
func (h *harness) addClass(id, owner string, weekdays []int, start string) *classroom.Class {
	h.t.Helper()
	c, err := classroom.New(id, tenant, owner, id, "9º ano", "História", h.clock.Now())
	if err != nil {
		h.t.Fatal(err)
	}
	if err := c.SetSchedule(weekdays, start, h.clock.Now()); err != nil {
		h.t.Fatal(err)
	}
	if err := h.repo.InsertClass(h.ctx(), c); err != nil {
		h.t.Fatal(err)
	}
	return c
}

func TestScheduleLessonCreatesEventAndLinksClass(t *testing.T) {
	h := newHarness(t)
	h.addClass("cls_9c", "usr_ana", []int{1, 3}, "08:10")
	p := h.createPlan() // 100 min, turma cls_9a
	before := p.Version

	ev, err := h.svc.ScheduleLesson(h.ctx(), h.ana, p.ID, plans.ScheduleInput{ClassID: "cls_9c", Date: "2026-06-01"})
	if err != nil {
		t.Fatalf("ScheduleLesson: %v", err)
	}
	wantStart := time.Date(2026, 6, 1, 8, 10, 0, 0, calevent.SchoolZone)
	if !ev.StartsAt.Equal(wantStart) || !ev.EndsAt.Equal(wantStart.Add(100*time.Minute)) {
		t.Errorf("horário = %s–%s, quer %s + 100 min", ev.StartsAt, ev.EndsAt, wantStart)
	}
	if ev.Kind != calevent.KindClass || ev.RefType != calevent.RefLessonPlan || ev.RefID != p.ID || ev.ClassID != "cls_9c" {
		t.Errorf("evento = %+v", ev)
	}
	if ev.Title != p.Info.Title {
		t.Errorf("título = %q, quer o do plano", ev.Title)
	}

	got, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if len(got.Info.ClassIDs) != 2 || got.Info.ClassIDs[1] != "cls_9c" {
		t.Errorf("turma não entrou no plano: %v", got.Info.ClassIDs)
	}
	if got.Version != before+1 {
		t.Errorf("versão = %d, quer %d (vincular turma é edição)", got.Version, before+1)
	}

	// Horário explícito vence o da turma; turma já vinculada não gera versão.
	ev2, err := h.svc.ScheduleLesson(h.ctx(), h.ana, p.ID, plans.ScheduleInput{ClassID: "cls_9c", Date: "2026-06-03", StartTime: "13:00"})
	if err != nil {
		t.Fatal(err)
	}
	if !ev2.StartsAt.Equal(time.Date(2026, 6, 3, 13, 0, 0, 0, calevent.SchoolZone)) {
		t.Errorf("início = %s, quer 13:00", ev2.StartsAt)
	}
	again, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if again.Version != got.Version {
		t.Errorf("versão mudou sem mudar turma: %d → %d", got.Version, again.Version)
	}

	list, err := h.svc.Lessons(h.ctx(), h.ana, p.ID)
	if err != nil || len(list) != 2 || list[0].ID != ev.ID {
		t.Fatalf("Lessons = %v err=%v", list, err)
	}
}

func TestScheduleLessonRejections(t *testing.T) {
	h := newHarness(t)
	h.addClass("cls_9c", "usr_ana", []int{1}, "")
	h.addClass("cls_8b", "usr_bruno", []int{2}, "")
	p := h.createPlan()

	cases := map[string]struct {
		actor lessonplan.Actor
		in    plans.ScheduleInput
		code  lessonplan.Code
	}{
		"turma de outro professor": {h.ana, plans.ScheduleInput{ClassID: "cls_8b", Date: "2026-06-01"}, lessonplan.CodeValidation},
		"turma inexistente":        {h.ana, plans.ScheduleInput{ClassID: "cls_x", Date: "2026-06-01"}, lessonplan.CodeValidation},
		"sem turma":                {h.ana, plans.ScheduleInput{Date: "2026-06-01"}, lessonplan.CodeValidation},
		"data inválida":            {h.ana, plans.ScheduleInput{ClassID: "cls_9c", Date: "01/06/2026"}, lessonplan.CodeValidation},
		"plano de outro professor": {h.bruno, plans.ScheduleInput{ClassID: "cls_8b", Date: "2026-06-01"}, lessonplan.CodeNotFound},
	}
	for name, c := range cases {
		if _, err := h.svc.ScheduleLesson(h.ctx(), c.actor, p.ID, c.in); lessonplan.CodeOf(err) != c.code {
			t.Errorf("%s: quer %s, veio %v", name, c.code, err)
		}
	}
	if list, _ := h.svc.Lessons(h.ctx(), h.ana, p.ID); len(list) != 0 {
		t.Errorf("recusas criaram %d aulas", len(list))
	}
}

func TestUnscheduleLesson(t *testing.T) {
	h := newHarness(t)
	h.addClass("cls_9c", "usr_ana", []int{1}, "")
	p := h.createPlan()
	other := h.createPlan()
	ev, _ := h.svc.ScheduleLesson(h.ctx(), h.ana, p.ID, plans.ScheduleInput{ClassID: "cls_9c", Date: "2026-06-01"})
	evOther, _ := h.svc.ScheduleLesson(h.ctx(), h.ana, other.ID, plans.ScheduleInput{ClassID: "cls_9c", Date: "2026-06-02"})

	// Falsificação: a aula de outro plano não sai por este.
	if err := h.svc.UnscheduleLesson(h.ctx(), h.ana, p.ID, evOther.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("remover aula de outro plano: quer not_found, veio %v", err)
	}
	if err := h.svc.UnscheduleLesson(h.ctx(), h.ana, p.ID, ev.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := h.svc.Lessons(h.ctx(), h.ana, p.ID); len(list) != 0 {
		t.Errorf("aula continua: %v", list)
	}
	if list, _ := h.svc.Lessons(h.ctx(), h.ana, other.ID); len(list) != 1 {
		t.Errorf("aula do outro plano sumiu: %v", list)
	}
}
