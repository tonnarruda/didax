package backoffice_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Gastos de IA em reais: totais batem com a soma das linhas, cada escola usa
// o câmbio do contrato (sem contrato, o da tabela), falhas e estornos
// aparecem por funcionalidade, e o filtro de escola abre por pessoa.
func TestAISpend(t *testing.T) {
	at := time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)
	h := newContractHarness(t, at)
	p := h.acceptedProposal(t, 8, nil)
	if _, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0); err != nil {
		t.Fatal(err)
	}
	other, _ := school.New("sch_b", "Escola B", at)
	if err := h.repo.InsertSchool(h.ctx, other); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.InsertUser(h.ctx, &identity.User{ID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", CreatedAt: at}); err != nil {
		t.Fatal(err)
	}
	opus := "claude-opus-5-5"
	tok := usage.Tokens{Input: 1000, Output: 500, CacheRead: 10_000}
	calls := []ports.AICall{
		{TenantID: "sch_a", UserID: "usr_ana", Feature: usage.FeaturePlanGenerate, Model: opus, OK: true, At: at, Tokens: tok, CostMicroUSD: 1_000_000, Priced: true},
		{TenantID: "sch_a", UserID: "usr_ana", Feature: usage.FeatureQuestions, Model: opus, OK: false, At: at.AddDate(0, 0, -2), CostMicroUSD: 500_000, Priced: true},
		{TenantID: "sch_a", UserID: "", Feature: usage.FeatureQuestions, Model: opus, OK: true, At: at, CostMicroUSD: 250_000, Priced: true},
		{TenantID: "sch_b", UserID: "usr_x", Feature: usage.FeaturePlanGenerate, Model: "modelo-sem-preco", OK: true, At: at},
		{TenantID: "sch_b", UserID: "usr_x", Feature: usage.FeaturePlanGenerate, Model: opus, OK: true, At: at, CostMicroUSD: 2_000_000, Priced: true},
		{TenantID: "sch_a", Feature: usage.FeaturePlanGenerate, Model: opus, OK: true, At: at.AddDate(0, -1, 0), CostMicroUSD: 9_000_000, Priced: true},
	}
	for _, c := range calls {
		if err := h.repo.RecordAICall(h.ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.repo.InsertCreditEntry(h.ctx, credits.Entry{ID: "cre_1", TenantID: "sch_a", UserID: "usr_ana", Period: "2026-03",
		Kind: credits.KindRefund, Feature: usage.FeatureQuestions, Credits: 3, At: at}); err != nil {
		t.Fatal(err)
	}
	svc := backoffice.New(backoffice.Deps{Users: h.repo, Schools: h.repo, Classes: h.repo, Audit: h.repo, Clock: h.clock,
		IDs: sys.NewIDGen(), Contracts: h.repo, Usage: h.repo, Proposals: h.repo,
		Credits: appcredits.New(h.repo, h.repo, h.repo, h.clock, sys.NewIDGen(), nil)})

	all, err := svc.AISpend(h.ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	// US$ 3,75 no mês a R$ 6,00 = R$ 22,50; o mês anterior não entra.
	if all.Period != "2026-03" || all.Total.CostMicroUSD != 3_750_000 || all.Total.CostCents != 2_250 || all.Total.Calls != 5 ||
		all.Total.Errors != 1 || all.Total.ErrorCostCents != 300 || all.Total.Unpriced != 1 || all.Total.RefundedCredits != 3 {
		t.Fatalf("total = %+v", all.Total)
	}
	var sum int64
	for _, f := range all.Features {
		sum += f.CostCents
	}
	if sum != all.Total.CostCents {
		t.Fatalf("soma por funcionalidade %d ≠ total %d", sum, all.Total.CostCents)
	}
	if all.Features[0].Feature != usage.FeaturePlanGenerate || all.Features[1].Refunds != 1 || all.Features[1].Errors != 1 {
		t.Fatalf("funcionalidades = %+v", all.Features)
	}
	if len(all.Schools) != 2 || all.Schools[0].SchoolID != "sch_b" || all.Schools[1].RevenueCents == 0 || all.Schools[0].RevenueCents != 0 ||
		all.Schools[1].TopFeature != usage.FeaturePlanGenerate {
		t.Fatalf("escolas = %+v", all.Schools)
	}
	var opusLine *backoffice.ModelSpend
	for i := range all.Models {
		if all.Models[i].Model == opus {
			opusLine = &all.Models[i]
		}
	}
	// 10 mil tokens lidos em cache: (4 − 0,20) US$/MTok = 38.000 µUS$ poupados.
	if opusLine == nil || opusLine.CacheSavingMicroUSD != 38_000 || opusLine.Tokens.CacheRead != 10_000 {
		t.Fatalf("modelo = %+v", opusLine)
	}
	// 10 de 31 dias: R$ 22,50 × 31 ÷ 10.
	if all.DaysInMonth != 31 || all.DaysElapsed != 10 || all.ProjectionCents != 2_250*31/10 || len(all.People) != 0 {
		t.Fatalf("projeção = %d dias %d/%d pessoas %d", all.ProjectionCents, all.DaysElapsed, all.DaysInMonth, len(all.People))
	}

	one, err := svc.AISpend(h.ctx, "2026-03", "sch_a")
	if err != nil {
		t.Fatal(err)
	}
	if one.SchoolName != "Escola A" || one.Total.CostMicroUSD != 1_750_000 || len(one.Schools) != 1 || len(one.People) != 2 {
		t.Fatalf("escola A = %+v", one)
	}
	if ana := one.People[0]; ana.Name != "Ana" || ana.Role != string(lessonplan.RoleProfessor) || ana.CostMicroUSD != 1_500_000 || ana.RefundedCredits != 3 {
		t.Fatalf("Ana = %+v", ana)
	}
	if one.People[1].UserID != "" {
		t.Fatalf("chamada sem pessoa = %+v", one.People[1])
	}

	closed, err := svc.AISpend(h.ctx, "2026-02", "")
	if err != nil || closed.Current || closed.ProjectionCents != 0 || closed.Total.CostMicroUSD != 9_000_000 || closed.DaysElapsed != 28 {
		t.Fatalf("mês fechado = %+v, %v", closed, err)
	}
	if _, err := svc.AISpend(h.ctx, "2020-01", ""); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("mês fora da janela devia dar 422: %v", err)
	}
	if _, err := svc.AISpend(h.ctx, "", "sch_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola inexistente devia dar 404: %v", err)
	}
}
