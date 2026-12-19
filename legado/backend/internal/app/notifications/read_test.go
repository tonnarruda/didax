package notifications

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

func TestMarkReadPersists(t *testing.T) {
	repo := memrepo.New()
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	clock := &sys.FixedClock{T: now}
	calSvc := calendar.New(repo, clock, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_1", Role: lessonplan.RoleProfessor}
	if _, err := calSvc.Create(context.Background(), actor, calendar.CreateInput{
		Title: "Reunião", Kind: calevent.KindMeeting, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	svc := New(calSvc, repo, repo, clock)
	items, err := svc.List(context.Background(), actor)
	if err != nil || len(items) != 1 || items[0].Read {
		t.Fatalf("antes = %#v %v", items, err)
	}
	if err := svc.MarkRead(context.Background(), actor, items[0].ID); err != nil {
		t.Fatal(err)
	}
	items, err = svc.List(context.Background(), actor)
	if err != nil || len(items) != 1 || !items[0].Read {
		t.Fatalf("depois = %#v %v", items, err)
	}
	if err := svc.MarkRead(context.Background(), actor, "  "); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("id vazio = %v", err)
	}
}
