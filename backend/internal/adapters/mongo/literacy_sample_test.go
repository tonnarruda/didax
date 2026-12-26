package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestReadingSampleMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	now := t0
	for _, id := range []string{"r1", "r2", "r3"} {
		at := &literacy.ReadingAttempt{ID: id, TenantID: tenant, ActivityID: "a_" + id, StudentID: "s", ClassID: "c1", Status: literacy.ReadingPublished, SubmittedAt: &now, PublishedAt: &now, CreatedAt: now, UpdatedAt: now,
			Parts: []literacy.ReadingPartResult{{Part: literacy.PartText, AudioKey: "k"}}, Checks: []literacy.SampleCheck{{DrawID: "velho", At: now, By: "c", OK: true, Note: "n"}}}
		if id == "r3" {
			at.Status, at.PublishedAt = literacy.ReadingCompleted, nil
		}
		if err := repo.InsertReadingAttempt(ctx, at); err != nil {
			t.Fatal(err)
		}
	}
	list, err := repo.ListPublishedReadings(ctx, tenant)
	if err != nil || len(list) != 2 || !list[0].HasAudio || !list[0].SubmittedAt.Equal(now) || len(list[0].Checks) != 1 || !list[0].Checks[0].OK {
		t.Fatalf("aprovadas = %+v %v", list, err)
	}
	for i := range list {
		list[i].Checks = nil
	}
	classes, _ := literacy.SampleCandidates(list, nil, now)
	d, err := literacy.NewReadingDraw("d1", tenant, 1, "coord", "semente", classes, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertReadingDraw(ctx, d); err != nil {
		t.Fatal(err)
	}
	d.ID = "d2"
	if err := repo.InsertReadingDraw(ctx, d); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("dois sorteios com o mesmo número = %v", err)
	}
	draws, err := repo.ListReadingDraws(ctx, tenant)
	if err != nil || len(draws) != 1 || !draws[0].Reproduces() {
		t.Fatalf("sorteios = %+v %v", draws, err)
	}
	// O que voltou do banco é reconhecido como já sorteado.
	if again, _ := literacy.SampleCandidates(list, draws, now); len(again) != 0 {
		t.Fatalf("sorteou de novo = %+v", again)
	}
	for name, c := range map[string]struct {
		f    ports.ReadingAttemptFilter
		want int
	}{"status": {ports.ReadingAttemptFilter{Status: literacy.ReadingCompleted}, 1}, "ids": {ports.ReadingAttemptFilter{IDs: []string{"r1", "r3"}}, 2},
		"atividades": {ports.ReadingAttemptFilter{ActivityIDs: []string{"a_r2"}}, 1}, "nenhuma atividade": {ports.ReadingAttemptFilter{ActivityIDs: []string{}}, 0}} {
		if got, err := repo.ListReadingAttempts(ctx, tenant, c.f); err != nil || len(got) != c.want {
			t.Errorf("filtro %s = %d %v", name, len(got), err)
		}
	}
	if other, _ := repo.ListReadingDraws(ctx, "sch_outra"); len(other) != 0 {
		t.Fatal("sorteio de outra escola")
	}
}
