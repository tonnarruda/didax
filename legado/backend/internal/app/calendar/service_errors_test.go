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

func TestInvalidActorOnAllMethods(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	svc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	event, err := svc.Create(ctx, actor, calendar.CreateInput{
		Title: "Aula", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	bad := lessonplan.Actor{TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	title := "X"
	tests := []struct {
		name string
		run  func() error
	}{
		{"Create", func() error {
			_, err := svc.Create(ctx, bad, calendar.CreateInput{Title: "X", Kind: calevent.KindClass, StartsAt: now, EndsAt: now.Add(time.Hour)})
			return err
		}},
		{"List", func() error { _, err := svc.List(ctx, bad, now, now.Add(time.Hour)); return err }},
		{"Get", func() error { _, err := svc.Get(ctx, bad, event.ID); return err }},
		{"Update", func() error { _, err := svc.Update(ctx, bad, event.ID, calevent.Patch{Title: &title}); return err }},
		{"Delete", func() error { return svc.Delete(ctx, bad, event.ID) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if lessonplan.CodeOf(tt.run()) != lessonplan.CodeValidation {
				t.Fatalf("%s deveria rejeitar ator inválido", tt.name)
			}
		})
	}
}
