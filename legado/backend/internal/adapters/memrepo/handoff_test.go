package memrepo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestHandoffRoundTrip(t *testing.T) {
	repo := memrepo.New()
	ctx := context.Background()
	if _, err := repo.FindHandoff(ctx, "sch_a", "usr_ana", "avaliacoes"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Find vazio = %v", err)
	}
	h := lessonplan.Handoff{
		Module: "avaliacoes",
		Seed:   lessonplan.HandoffSeed{Title: "Frações", SourcePlanID: "lp_1", Objectives: []string{"o"}},
	}
	if err := repo.UpsertHandoff(ctx, "sch_a", "usr_ana", "avaliacoes", h); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindHandoff(ctx, "sch_a", "usr_ana", "avaliacoes")
	if err != nil || got.Seed.Title != "Frações" {
		t.Fatalf("Find = %+v %v", got, err)
	}
	got.Seed.Objectives[0] = "mutado"
	again, err := repo.FindHandoff(ctx, "sch_a", "usr_ana", "avaliacoes")
	if err != nil || again.Seed.Objectives[0] != "o" {
		t.Fatalf("clone = %+v %v", again, err)
	}
	if err := repo.UpsertHandoff(ctx, "", "usr_ana", "avaliacoes", h); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("tenant vazio = %v", err)
	}
}

func TestNotificationReadRoundTrip(t *testing.T) {
	repo := memrepo.New()
	ctx := context.Background()
	ids, err := repo.NotificationReadIDs(ctx, "sch_a", "usr_ana")
	if err != nil || len(ids) != 0 {
		t.Fatalf("vazio = %v %v", ids, err)
	}
	if err := repo.MarkNotificationRead(ctx, "sch_a", "usr_ana", "event-1"); err != nil {
		t.Fatal(err)
	}
	ids, err = repo.NotificationReadIDs(ctx, "sch_a", "usr_ana")
	if err != nil || !ids["event-1"] {
		t.Fatalf("lidas = %v %v", ids, err)
	}
	ids["event-1"] = false
	again, err := repo.NotificationReadIDs(ctx, "sch_a", "usr_ana")
	if err != nil || !again["event-1"] {
		t.Fatalf("clone = %v %v", again, err)
	}
	if err := repo.MarkNotificationRead(ctx, "sch_a", "usr_ana", "  "); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("id vazio = %v", err)
	}
}
