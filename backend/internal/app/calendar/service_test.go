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
