package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestHandoffRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	if _, err := repo.FindHandoff(ctx, tenant, "usr_ana", "avaliacoes"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Find vazio = %v", err)
	}
	h := lessonplan.Handoff{
		Module: "avaliacoes",
		Seed:   lessonplan.HandoffSeed{Title: "Frações", SourcePlanID: "lp_1", Objectives: []string{"o"}},
	}
	if err := repo.UpsertHandoff(ctx, tenant, "usr_ana", "avaliacoes", h); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindHandoff(ctx, tenant, "usr_ana", "avaliacoes")
	if err != nil || got.Seed.Title != "Frações" || got.Seed.SourcePlanID != "lp_1" {
		t.Fatalf("Find = %+v %v", got, err)
	}
	if err := repo.UpsertHandoff(ctx, "", "usr_ana", "avaliacoes", h); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("tenant vazio = %v", err)
	}
}

func TestHandoffSlidesRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	h := lessonplan.Handoff{
		Module: "slides",
		Seed:   lessonplan.HandoffSeed{Title: "Slides BNCC", SourcePlanID: "lp_2", Outline: []string{"A", "B"}},
	}
	if err := repo.UpsertHandoff(ctx, tenant, "usr_ana", "slides", h); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindHandoff(ctx, tenant, "usr_ana", "slides")
	if err != nil || got.Seed.Title != "Slides BNCC" || len(got.Seed.Outline) != 2 {
		t.Fatalf("Find slides = %+v %v", got, err)
	}
	if _, err := repo.FindHandoff(ctx, tenant, "usr_ana", "avaliacoes"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("módulo avaliacões não deveria herdar slides: %v", err)
	}
}

func TestNotificationReadRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	ids, err := repo.NotificationReadIDs(ctx, tenant, "usr_ana")
	if err != nil || len(ids) != 0 {
		t.Fatalf("vazio = %v %v", ids, err)
	}
	if err := repo.MarkNotificationRead(ctx, tenant, "usr_ana", "event-1"); err != nil {
		t.Fatal(err)
	}
	ids, err = repo.NotificationReadIDs(ctx, tenant, "usr_ana")
	if err != nil || !ids["event-1"] {
		t.Fatalf("lidas = %v %v", ids, err)
	}
	if err := repo.MarkNotificationRead(ctx, tenant, "usr_ana", ""); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("id vazio = %v", err)
	}
}
