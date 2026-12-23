package mongo_test

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

// DIDAX-COM-005: condições gravadas antes dos campos novos são lidas com o
// estratégico, a comissão e os meses padrão; gravadas, voltam iguais. O
// contrato e a proposta guardam responsável, comissão e aprovação.
func TestMonetizationFieldsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Collection(mongoadapter.CollBackofficeSettings).InsertOne(ctx, bson.M{"_id": "price_table",
		"setup_fee_cents": 150_000, "upfront_discount_pct": 8, "pilot_months": 3, "pilot_discount_pct": 50, "version": 2}); err != nil {
		t.Fatal(err)
	}
	old, err := repo.PriceTable(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if old.UpfrontDiscountPct != 8 || old.StrategicDiscountPct != 8 || old.CommissionPct != 10 || old.CommissionMonths != 12 {
		t.Fatalf("tabela antiga: %+v", old)
	}
	next := old
	next.UpfrontDiscountPct, next.StrategicDiscountPct, next.CommissionPct, next.CommissionMonths = 5, 8, 0, 6
	if err := repo.SavePriceTable(ctx, next, old.Version); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.PriceTable(ctx)
	if got.UpfrontDiscountPct != 5 || got.StrategicDiscountPct != 8 || got.CommissionPct != 0 || got.CommissionMonths != 6 {
		t.Fatalf("tabela gravada (comissão 0 não volta ao padrão): %+v", got)
	}

	t0 := time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)
	c := contract.Contract{ID: "ctr_1", SchoolID: "sch_a", Version: 1, Status: contract.StatusCurrent, Mode: "por_aluno", Package: "core",
		Students: 100, StudentPriceCents: 2_400, MonthlyCents: 240_000, StartsOn: "2026-02-15", EndsOn: "2027-02-14", BillingDay: 10,
		SalesRep: "Ana", CommissionPct: 10, CommissionMonths: 12, DiscountApprovedBy: "Diretoria", CreatedAt: t0}
	if err := repo.InsertContract(ctx, &c); err != nil {
		t.Fatal(err)
	}
	cur, err := repo.CurrentContract(ctx, "sch_a")
	if err != nil || cur.SalesRep != "Ana" || cur.CommissionPct != 10 || cur.CommissionMonths != 12 || cur.DiscountApprovedBy != "Diretoria" {
		t.Fatalf("contrato: %+v %v", cur, err)
	}

	p := proposal.Proposal{ID: "prp_1", Number: 1, Status: proposal.StatusDraft, Version: 1, CreatedAt: t0, UpdatedAt: t0,
		Customer: proposal.Customer{Name: "Escola A"},
		Terms: proposal.Terms{Mode: proposal.ModePerStudent, Package: "core", Students: 100, Months: 12, ValidUntil: "2026-03-01",
			Upfront: true, UpfrontDiscountPct: 8, StrategicDiscount: true, DiscountJustification: "rede grande", DiscountApprovedBy: "Diretoria",
			SalesRep: "Ana", CommissionPct: 10, CommissionMonths: 12}}
	if err := repo.InsertProposal(ctx, &p); err != nil {
		t.Fatal(err)
	}
	gp, err := repo.GetProposal(ctx, "prp_1")
	if err != nil {
		t.Fatal(err)
	}
	if tm := gp.Terms; !tm.StrategicDiscount || tm.DiscountJustification != "rede grande" || tm.DiscountApprovedBy != "Diretoria" ||
		tm.SalesRep != "Ana" || tm.CommissionPct != 10 || tm.CommissionMonths != 12 {
		t.Fatalf("proposta: %+v", gp.Terms)
	}
}
