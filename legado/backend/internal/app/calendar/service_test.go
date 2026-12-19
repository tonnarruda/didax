package calendar_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCreateListUpdateDelete(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	event, err := svc.Create(context.Background(), actor, calendar.CreateInput{
		Title: "Aula", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	items, err := svc.List(context.Background(), actor, now.Add(-time.Hour), now.Add(2*time.Hour))
	if err != nil || len(items) != 1 {
		t.Fatalf("List() = %+v, %v", items, err)
	}
	title := "Reunião"
	event, err = svc.Update(context.Background(), actor, event.ID, calevent.Patch{Title: &title})
	if err != nil || event.Title != title {
		t.Fatalf("Update() = %+v, %v", event, err)
	}
	if err := svc.Delete(context.Background(), actor, event.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(context.Background(), actor, event.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() após Delete = %v", err)
	}
}

func TestListRejectsInvalidInterval(t *testing.T) {
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	now := time.Now()
	if _, err := svc.List(context.Background(), actor, time.Time{}, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("intervalo zero = %v", err)
	}
	if _, err := svc.List(context.Background(), actor, now, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("to <= from = %v", err)
	}
}

func TestCoordinatorCannotCreateEvent(t *testing.T) {
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_1", Role: lessonplan.RoleCoordinator}
	now := time.Now()
	_, err := svc.Create(context.Background(), coord, calendar.CreateInput{
		Title: "X", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour),
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Create(coord) = %v", err)
	}
}

func TestGetNotFoundForOtherOwner(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{UserID: "usr_bruno", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	event, err := svc.Create(context.Background(), ana, calendar.CreateInput{
		Title: "Aula", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(context.Background(), bruno, event.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() = %v", err)
	}
}

func TestCoordinatorCannotUpdateOrDelete(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_1", Role: lessonplan.RoleCoordinator}
	event, err := svc.Create(ctx, ana, calendar.CreateInput{
		Title: "Aula", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	title := "X"
	if _, err := svc.Update(ctx, coord, event.ID, calevent.Patch{Title: &title}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Update(coord) = %v", err)
	}
	if err := svc.Delete(ctx, coord, event.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Delete(coord) = %v", err)
	}
}

func TestUpdateRejectsInvalidPatch(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	event, err := svc.Create(context.Background(), actor, calendar.CreateInput{
		Title: "Aula", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := svc.Update(context.Background(), actor, event.ID, calevent.Patch{Title: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestCreateRejectsInvalidEvent(t *testing.T) {
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	now := time.Now()
	if _, err := svc.Create(context.Background(), actor, calendar.CreateInput{
		Title: "  ", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour),
	}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create() = %v", err)
	}
}

func TestStudentSeesEventsOfEnrolledClasses(t *testing.T) {
	// M3: a busca era pelo dono do evento; o aluno não cria eventos e nunca
	// via a prova marcada para a turma dele.
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	ctx := context.Background()
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	for _, in := range []calendar.CreateInput{
		{Title: "Prova 9A", Kind: calevent.KindAssessment, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), ClassID: "cls_9a"},
		{Title: "Prova 9B", Kind: calevent.KindAssessment, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), ClassID: "cls_9b"},
		{Title: "Reunião pessoal", Kind: calevent.KindClass, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)},
	} {
		if _, err := svc.Create(ctx, prof, in); err != nil {
			t.Fatal(err)
		}
	}

	stu := lessonplan.Actor{UserID: "stu_bia", TenantID: "sch_1", Role: lessonplan.RoleStudent, ClassIDs: []string{"cls_9a"}}
	items, err := svc.List(ctx, stu, now, now.AddDate(0, 0, 7))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Title != "Prova 9A" {
		t.Fatalf("aluna do 9A viu %+v; quer só a Prova 9A", items)
	}

	noClass := stu
	noClass.ClassIDs = nil
	if items, _ := svc.List(ctx, noClass, now, now.AddDate(0, 0, 7)); len(items) != 0 {
		t.Fatalf("aluno sem turma viu %d eventos", len(items))
	}

	// A professora continua vendo os próprios três eventos.
	if items, _ := svc.List(ctx, prof, now, now.AddDate(0, 0, 7)); len(items) != 3 {
		t.Fatalf("professora viu %d eventos, quer 3", len(items))
	}
}
