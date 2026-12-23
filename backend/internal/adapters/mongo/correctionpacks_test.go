package mongo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Pacotes do Letramento contra o Mongo real, com o vigia de escola ligado:
// consumo atômico até o fim do pacote, validade, chave única e devolução.
func TestCorrectionPacksMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	p := correctionpack.Pack{ID: "lpk_1", TenantID: "sch_a", Name: "2 correções", Corrections: 2, StartsAt: now, ExpiresAt: now.AddDate(0, 12, 0), CreatedAt: now}
	if err := repo.InsertCorrectionPack(ctx, p); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if ok, err := repo.ConsumeCorrectionPack(ctx, "sch_a", "lpk_1", now); err != nil || !ok {
			t.Fatalf("consumo %d: %v %v", i+1, ok, err)
		}
	}
	if ok, _ := repo.ConsumeCorrectionPack(ctx, "sch_a", "lpk_1", now); ok {
		t.Fatal("consumiu além do pacote")
	}
	if ok, _ := repo.ConsumeCorrectionPack(ctx, "sch_b", "lpk_1", now); ok {
		t.Fatal("outra escola consumiu o pacote")
	}
	if err := repo.ReturnCorrectionPack(ctx, "sch_a", "lpk_1"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := repo.ConsumeCorrectionPack(ctx, "sch_a", "lpk_1", now.AddDate(1, 0, 1)); ok {
		t.Fatal("consumiu pacote vencido")
	}
	list, err := repo.ListCorrectionPacks(ctx, "sch_a")
	if err != nil || len(list) != 1 || list[0].Used != 1 {
		t.Fatalf("lista: %+v %v", list, err)
	}

	u := correctionpack.Use{Key: "lit:evaluate:v1", TenantID: "sch_a", PackID: "lpk_1", UserID: "usr_p", At: now}
	if err := repo.InsertCorrectionUse(ctx, u); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertCorrectionUse(ctx, u); !errors.Is(err, ports.ErrCorrectionUseExists) {
		t.Fatalf("chave repetida: %v", err)
	}
	if got, err := repo.FindCorrectionUse(ctx, "sch_a", u.Key); err != nil || got.PackID != "lpk_1" {
		t.Fatalf("busca: %+v %v", got, err)
	}
	if n, err := repo.CountCorrectionUses(ctx, "sch_a", now.Add(-time.Hour), now.Add(time.Hour)); err != nil || n["sch_a"] != 1 {
		t.Fatalf("contagem: %v %v", n, err)
	}
	if n, err := repo.CountCorrectionUses(mongoadapter.CrossTenant(ctx, "teste"), "", now.Add(-time.Hour), now.Add(time.Hour)); err != nil || n["sch_a"] != 1 {
		t.Fatalf("contagem geral: %v %v", n, err)
	}
	if ok, err := repo.MarkCorrectionUseRefunded(ctx, "sch_a", u.Key); err != nil || !ok {
		t.Fatalf("devolver: %v %v", ok, err)
	}
	if ok, _ := repo.MarkCorrectionUseRefunded(ctx, "sch_a", u.Key); ok {
		t.Fatal("devolveu duas vezes")
	}
}

// Contador semanal de ações de IA contra o Mongo real: para no limite,
// mesmo com várias chamadas ao mesmo tempo, e devolve sem passar de zero.
func TestWeeklyAIActionsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	results := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			ok, err := repo.AddWeeklyAIAction(ctx, "sch_a", "usr_p", "2026-W52", 3)
			if err != nil {
				t.Error(err)
			}
			results <- ok
		}()
	}
	passed := 0
	for i := 0; i < 10; i++ {
		if <-results {
			passed++
		}
	}
	if passed != 3 {
		t.Fatalf("passaram %d de 10, limite 3", passed)
	}
	if err := repo.UndoWeeklyAIAction(ctx, "sch_a", "usr_p", "2026-W52"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := repo.AddWeeklyAIAction(ctx, "sch_a", "usr_p", "2026-W52", 3); !ok {
		t.Fatal("depois de devolver, devia passar")
	}
	if ok, _ := repo.AddWeeklyAIAction(ctx, "sch_a", "usr_p", "2026-W53", 3); !ok {
		t.Fatal("semana nova começa zerada")
	}
	if ok, _ := repo.AddWeeklyAIAction(ctx, "sch_b", "usr_p", "2026-W52", 3); !ok {
		t.Fatal("outra escola tem contador próprio")
	}
}

// Franquia mensal (2026-12-23): pacote de mês futuro não é consumido antes
// de começar; cortar o contrato faz vencer os pacotes dele.
func TestContractPacksStartAndCutMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC)
	next := time.Date(2026, 4, 1, 3, 0, 0, 0, time.UTC)
	end := time.Date(2027, 3, 1, 3, 0, 0, 0, time.UTC)
	for _, p := range []correctionpack.Pack{
		{ID: "lpk_mar", TenantID: "sch_a", ContractID: "ctr_1", Name: "mar", Corrections: 2, StartsAt: now.Add(-time.Hour), ExpiresAt: end, CreatedAt: now},
		{ID: "lpk_abr", TenantID: "sch_a", ContractID: "ctr_1", Name: "abr", Corrections: 2, StartsAt: next, ExpiresAt: end, CreatedAt: now},
	} {
		if err := repo.InsertCorrectionPack(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if ok, err := repo.ConsumeCorrectionPack(ctx, "sch_a", "lpk_abr", now); err != nil || ok {
		t.Fatalf("pacote de abril consumido em março: %v %v", ok, err)
	}
	if ok, err := repo.ConsumeCorrectionPack(ctx, "sch_a", "lpk_mar", now); err != nil || !ok {
		t.Fatalf("pacote de março: %v %v", ok, err)
	}
	cut := time.Date(2026, 3, 20, 3, 0, 0, 0, time.UTC)
	if n, err := repo.CutContractPacks(ctx, "sch_a", "ctr_1", cut); err != nil || n != 2 {
		t.Fatalf("corte = %d %v", n, err)
	}
	if ok, _ := repo.ConsumeCorrectionPack(ctx, "sch_a", "lpk_abr", next.Add(time.Hour)); ok {
		t.Fatal("pacote de abril consumido depois do corte")
	}
	packs, _ := repo.ListCorrectionPacks(ctx, "sch_a")
	if len(packs) != 2 || packs[0].ContractID != "ctr_1" || !packs[0].ExpiresAt.Equal(cut) {
		t.Fatalf("relidos: %+v", packs)
	}
}
