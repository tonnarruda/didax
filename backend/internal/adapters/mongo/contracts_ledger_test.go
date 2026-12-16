package mongo_test

import (
	"context"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SPEC-026 T-16 e SD-01 contra o Mongo real: o livro aceita um lançamento
// por número; dois operadores no mesmo número, um grava e o outro recebe 409.
// Mensalidades, cancelamento e fim do contrato voltam como gravados.
func TestContractLedgerMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	c := contract.Contract{ID: "ctr_1", SchoolID: "sch_a", ProposalID: "prp_1", Version: 1, Status: contract.StatusCurrent,
		Mode: "por_professor", Package: "core", Teachers: 10, CreditsPerTeacher: 200, MonthlyCents: 240_000,
		StartsOn: "2026-02-15", EndsOn: "2027-02-14", BillingDay: 10, RenewedFrom: "ctr_0", CreatedAt: t0}
	if err := repo.InsertContract(ctx, &c); err != nil {
		t.Fatal(err)
	}
	sched := c.Schedule(t0)
	if err := repo.EnsureCharges(ctx, sched); err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureCharges(ctx, sched); err != nil { // idempotente
		t.Fatal(err)
	}
	charges, err := repo.ListCharges(ctx, "sch_a")
	if err != nil || len(charges) != 12 || charges[0].ContractVersion != 1 {
		t.Fatalf("mensalidades: %d %v", len(charges), err)
	}

	// Concorrência: 8 pagamentos com o mesmo número; só um grava.
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, conflicts := 0, 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			e := contract.Entry{ID: "pay_" + string(rune('a'+i)), SchoolID: "sch_a", Seq: 1, Kind: contract.EntryPayment,
				On: "2026-02-20", AmountCents: 240_000, Allocations: []contract.Allocation{{ChargeID: charges[0].ID, Cents: 240_000}}, CreatedAt: t0}
			err := repo.AppendEntry(ctx, &e)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case lessonplan.CodeOf(err) == lessonplan.CodeVersionConflict:
				conflicts++
			default:
				t.Errorf("erro inesperado: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if ok != 1 || conflicts != 7 {
		t.Fatalf("um grava, sete 409: %d %d", ok, conflicts)
	}
	// Outra escola usa o próprio número 1.
	if err := repo.AppendEntry(ctx, &contract.Entry{ID: "pay_z", SchoolID: "sch_b", Seq: 1, Kind: contract.EntryPayment, CreatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	entries, err := repo.ListEntries(ctx, "sch_a")
	if err != nil || len(entries) != 1 || len(entries[0].Allocations) != 1 || entries[0].Allocations[0].Cents != 240_000 {
		t.Fatalf("livro: %+v %v", entries, err)
	}
	if b := contract.NewBook(charges, entries, "2026-02-20"); b.Version != 1 {
		t.Fatalf("número do livro: %d", b.Version)
	}

	// Cancelamento e valor novo voltam como gravados.
	ch := charges[11]
	ch.CancelledOn, ch.CancelReason = "2026-09-10", "contrato encerrado: teste"
	up := charges[10]
	up.AmountCents, up.ContractVersion, up.PriceKept = 288_000, 2, true
	if err := repo.UpdateCharges(ctx, []contract.Charge{ch, up}); err != nil {
		t.Fatal(err)
	}
	charges, _ = repo.ListCharges(ctx, "sch_a")
	if !charges[11].Cancelled() || charges[10].AmountCents != 288_000 || charges[10].ContractVersion != 2 || !charges[10].PriceKept {
		t.Fatalf("depois: %+v / %+v", charges[11], charges[10])
	}

	// Fim do contrato só a partir da situação esperada.
	ended := c
	ended.Status, ended.EndedOn, ended.EndReason = contract.StatusEnded, "2026-09-10", "teste"
	if err := repo.SetContractStatus(ctx, &ended, contract.StatusRenewed); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("situação errada: %v", err)
	}
	if err := repo.SetContractStatus(ctx, &ended, contract.StatusCurrent); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CurrentContract(ctx, "sch_a"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("sem vigente: %v", err)
	}
	versions, _ := repo.ContractVersions(ctx, "sch_a")
	if versions[0].EndedOn != "2026-09-10" || versions[0].RenewedFrom != "ctr_0" {
		t.Fatalf("versão: %+v", versions[0])
	}
}
