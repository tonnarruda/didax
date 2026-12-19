package memrepo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-022 MD-42: mesma regra de contagem do Mongo.
func TestModuleContentCounts(t *testing.T) {
	ctx := context.Background()
	r := memrepo.New()
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(r.InsertMaterial(ctx, &material.Material{ID: "m1", TenantID: "sch_v"}))
	must(r.InsertMaterial(ctx, &material.Material{ID: "m2", TenantID: "sch_outra"}))
	must(r.InsertQuiz(ctx, &quiz.Quiz{ID: "q1", TenantID: "sch_v"}))
	must(r.InsertQuiz(ctx, &quiz.Quiz{ID: "q2", TenantID: "sch_v", DeletedAt: &now}))
	must(r.InsertSession(ctx, &live.Session{ID: "l1", TenantID: "sch_v", Code: "111111", State: live.StateLobby}))
	must(r.InsertSession(ctx, &live.Session{ID: "l2", TenantID: "sch_v", Code: "222222", State: live.StateFinished}))
	must(r.InsertGuardianLink(ctx, &guardian.Link{ID: "g1", TenantID: "sch_v", Status: guardian.StatusActive}))
	must(r.InsertGuardianLink(ctx, &guardian.Link{ID: "g2", TenantID: "sch_v", Status: guardian.StatusRevoked}))
	must(r.InsertActivity(ctx, &literacy.Activity{ID: "lac1", TenantID: "sch_v"}))

	got, err := r.ModuleContentCounts(ctx, "sch_v")
	if err != nil {
		t.Fatal(err)
	}
	if want := (ports.ModuleContentCounts{Materials: 1, Quizzes: 1, OpenLiveSessions: 1, GuardianLinks: 1, LiteracyActivities: 1}); got != want {
		t.Fatalf("contagem = %+v, quer %+v", got, want)
	}
}
