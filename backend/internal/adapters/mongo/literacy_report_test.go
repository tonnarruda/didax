package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

func TestReadingReportMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	from, to := t0, t0.Add(48*time.Hour)
	add := func(id, class string, at time.Time, st literacy.ReadingAttemptStatus) {
		t.Helper()
		if err := repo.InsertReadingAttempt(ctx, &literacy.ReadingAttempt{ID: id, TenantID: tenant, ActivityID: "act_" + id, StudentID: "s", StudentName: "Ana", ClassID: class, Status: st, SubmittedAt: &at, PublishedAt: &at, CreatedAt: at, UpdatedAt: at,
			Parts: []literacy.ReadingPartResult{{Part: literacy.PartText, AudioKey: "k", Words: []literacy.RecognizedWord{{Text: "o"}}, Metrics: &literacy.ReadingMetrics{WCPM: 60, Accuracy: 0.9},
				Analysis: &literacy.ReadingAnalysis{Model: "m", Version: "3", Transcript: "segredo", At: at}}}}); err != nil {
			t.Fatal(err)
		}
	}
	add("inicio", "c1", from, literacy.ReadingPublished)
	add("fim", "c1", to, literacy.ReadingPublished) // o fim não entra
	add("antes", "c1", from.Add(-time.Second), literacy.ReadingPublished)
	add("revisao", "c1", from, literacy.ReadingCompleted)
	add("outra", "c2", from, literacy.ReadingPublished)
	list, err := repo.ListReadingResults(ctx, tenant, []string{"c1"}, from, to)
	if err != nil || len(list) != 1 || list[0].ID != "inicio" {
		t.Fatalf("leituras = %+v %v", list, err)
	}
	if p := list[0].Parts[0]; p.Metrics.WCPM != 60 || p.Analysis.Model != "m" || p.Analysis.Transcript != "" || len(p.Words) != 0 {
		t.Errorf("parte = %+v", p)
	}
	if l, err := repo.ListReadingResults(ctx, tenant, nil, from, to); err != nil || len(l) != 0 {
		t.Errorf("sem turmas = %v %v", l, err)
	}
	if err := repo.InsertReadingActivity(ctx, &literacy.ReadingActivity{ID: "act_inicio", TenantID: tenant, Text: literacy.ReadingText{Title: "A pipa", Difficulty: "facil"}, CreatedAt: t0, UpdatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	if as, err := repo.FindReadingActivities(ctx, tenant, []string{"act_inicio", "nada"}); err != nil || len(as) != 1 || as[0].Text.Difficulty != "facil" {
		t.Errorf("avaliações = %+v %v", as, err)
	}
	if as, _ := repo.FindReadingActivities(ctx, "outra_escola", []string{"act_inicio"}); len(as) != 0 {
		t.Error("avaliação de outra escola")
	}
}
