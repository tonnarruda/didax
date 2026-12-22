package mongo_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Franquia de IA com Mongo real: consumo somado sem perder incremento em
// chamadas simultâneas, extra por mês e o vigia de escola aceitando o _id
// composto (escola|config, escola|mês).
func TestAIBudgetMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	if _, ok, err := repo.FindAIBudget(ctx, "sch_a"); err != nil || ok {
		t.Fatalf("sem franquia: ok=%v err=%v", ok, err)
	}
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	if err := repo.PutAIBudget(ctx, ports.AIBudget{TenantID: "sch_a", MonthlyCents: 15_000, UpdatedAt: now, UpdatedBy: "op"}); err != nil {
		t.Fatal(err)
	}
	b, ok, err := repo.FindAIBudget(ctx, "sch_a")
	if err != nil || !ok || b.MonthlyCents != 15_000 || b.UpdatedBy != "op" {
		t.Fatalf("franquia = %+v ok=%v err=%v", b, ok, err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := repo.AddAIBudgetSpend(ctx, "sch_a", "2026-12", 1_000); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if err := repo.AddAIBudgetExtra(ctx, "sch_a", "2026-12", 5_000); err != nil {
		t.Fatal(err)
	}
	m, err := repo.AIBudgetMonth(ctx, "sch_a", "2026-12")
	if err != nil || m.SpentMicroUSD != 20_000 || m.ExtraCents != 5_000 {
		t.Fatalf("mês = %+v err=%v", m, err)
	}
	if m, _ := repo.AIBudgetMonth(ctx, "sch_b", "2026-12"); m.SpentMicroUSD != 0 {
		t.Fatalf("outra escola herdou consumo: %+v", m)
	}
	list, err := repo.ListAIBudgets(ctx)
	if err != nil || len(list) != 1 || list[0].TenantID != "sch_a" {
		t.Fatalf("lista = %+v err=%v", list, err)
	}
}
