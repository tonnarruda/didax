package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Proteção contra geração duplicada: pendente, concluída, abandonada e falha.
func TestIdempotencyStoreMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	t0 := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	exp := t0.Add(24 * time.Hour)

	if rec, started, err := repo.BeginIdempotent(ctx, "k", t0, exp); err != nil || !started || rec != nil {
		t.Fatalf("primeira = %v %v %v", rec, started, err)
	}
	rec, started, err := repo.BeginIdempotent(ctx, "k", t0.Add(time.Second), exp)
	if err != nil || started || rec.State != ports.IdempotentPending || !rec.StartedAt.Equal(t0) {
		t.Fatalf("repetição pendente = %+v %v %v", rec, started, err)
	}
	// Assumir exige o started_at visto: só uma das repetições assume.
	if ok, err := repo.TakeOverIdempotent(ctx, "k", t0, t0.Add(time.Hour)); !ok || err != nil {
		t.Fatalf("assumir = %v %v", ok, err)
	}
	if ok, _ := repo.TakeOverIdempotent(ctx, "k", t0, t0.Add(time.Hour)); ok {
		t.Fatal("assumiu duas vezes")
	}
	if err := repo.CompleteIdempotent(ctx, "k", 201, "application/json", []byte(`{"id":"p1"}`)); err != nil {
		t.Fatal(err)
	}
	rec, started, _ = repo.BeginIdempotent(ctx, "k", t0.Add(2*time.Hour), exp)
	if started || rec.State != ports.IdempotentDone || rec.Status != 201 || string(rec.Body) != `{"id":"p1"}` {
		t.Fatalf("concluída = %+v %v", rec, started)
	}
	// Concluída não é apagada por abort (só pendente).
	_ = repo.AbortIdempotent(ctx, "k")
	if _, started, _ := repo.BeginIdempotent(ctx, "k", t0, exp); started {
		t.Fatal("abort apagou resposta concluída")
	}
	// Falha: a chave some e a próxima tentativa começa de novo.
	_, _, _ = repo.BeginIdempotent(ctx, "f", t0, exp)
	if err := repo.AbortIdempotent(ctx, "f"); err != nil {
		t.Fatal(err)
	}
	if _, started, _ := repo.BeginIdempotent(ctx, "f", t0, exp); !started {
		t.Fatal("chave com falha não recomeçou")
	}
}
