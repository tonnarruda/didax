package backoffice_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/commercialplan"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// newCommercialHarness é o harness de contrato com os cadastros do 2.0.
func newCommercialHarness(t *testing.T, at time.Time) *contractHarness {
	t.Helper()
	h := newContractHarness(t, at)
	repo := h.repo
	h.svc = backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Audit: repo, Clock: h.clock,
		IDs: sys.NewIDGen(), Proposals: repo, Contracts: repo, Modules: repo, Records: repo, Students: repo, Enrollments: repo})
	return h
}

// RF-006, D-13: MRR, ARR, ticket médio, série e churn de receita.
func TestFinanceOverviewIndicators(t *testing.T) {
	h := newCommercialHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	if _, err := h.svc.EnsureOrganizations(h.ctx); err != nil {
		t.Fatal(err)
	}
	h.flatPrices(t)
	p := h.acceptedProposal(t, 120, nil)
	if _, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0); err != nil {
		t.Fatal(err)
	}
	fi, err := h.svc.FinanceOverview(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if fi.MRRCents != 288_000 || fi.ARRCents != 288_000*12 || fi.PayingOrgs != 1 || fi.TicketCents != 288_000 {
		t.Fatalf("indicadores = %+v", fi)
	}
	last, prev := fi.Series[len(fi.Series)-1], fi.Series[len(fi.Series)-2]
	if len(fi.Series) != 12 || last.Month != "2026-03" || last.Cents != 288_000 || prev.Cents != 0 {
		t.Fatalf("série = %+v", fi.Series)
	}

	// Abril: a mensalidade de março (vence dia 10) não foi paga.
	h.clock.T = time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	fi, _ = h.svc.FinanceOverview(h.ctx)
	if fi.OverdueCents <= 0 || fi.OverdueSchool != 1 || fi.ChurnCents != 0 {
		t.Fatalf("inadimplência = %+v", fi)
	}
	versions, _ := h.repo.ContractVersions(h.ctx, "sch_a")
	if _, err := h.svc.EndContract(h.ctx, "sch_a", versions[0].Version, contract.EndInput{EndedOn: "2026-04-15", Reason: "cancelou"}); err != nil {
		t.Fatal(err)
	}
	fi, _ = h.svc.FinanceOverview(h.ctx)
	if fi.MRRCents != 0 || fi.ChurnCents != 288_000 || fi.ChurnPercent != 100 || fi.PayingOrgs != 0 {
		t.Fatalf("depois do encerramento = %+v", fi)
	}
}

// RF-005 regras 7 e 8, D-11: mudar o preço cria versão; os termos da escola
// guardam a versão do plano; licenciamento alerta quando passa da licença.
func TestPlansVersionAndSchoolTerms(t *testing.T) {
	h := newCommercialHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	if err := h.svc.EnsurePlanSeed(h.ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.EnsurePlanSeed(h.ctx); err != nil {
		t.Fatal(err)
	}
	plans, _ := h.svc.ListPlans(h.ctx)
	if len(plans) != 2 {
		t.Fatalf("seed = %d planos", len(plans))
	}
	core := plans[0]
	terms, err := h.svc.SetSchoolTerms(h.ctx, "sch_a", backoffice.TermsInput{PlanID: core.ID, LicensedStudents: 300, DiscountCents: 10_000, Conditions: "piloto"})
	if err != nil || terms.PlanVersion != 1 || len(terms.History) != 1 {
		t.Fatalf("termos = %+v %v", terms, err)
	}
	edit := core
	edit.Terms.PricePerStudentCents = 550
	upd, err := h.svc.UpdatePlan(h.ctx, core.ID, edit)
	if err != nil || upd.Version != 2 || len(upd.Versions) != 2 {
		t.Fatalf("versão = %+v %v", upd, err)
	}
	rows, err := h.svc.ContractsOverview(h.ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("contratos = %+v %v", rows, err)
	}
	// A escola continua na v1: 300 × 490 = 147.000 − 10.000 de desconto.
	if r := rows[0]; r.Status != backoffice.ContractNone || r.PlanName != "Core" || r.ReferenceCents != 137_000 || r.Licensing.Licensed != 300 {
		t.Fatalf("linha = %+v", r)
	}
	if h.audit(t, backoffice.ActionPlanPrice) != 1 || h.audit(t, backoffice.ActionTermsUpdate) != 1 {
		t.Fatal("auditoria")
	}
	if _, err := h.svc.SetSchoolTerms(h.ctx, "sch_a", backoffice.TermsInput{PlanID: core.ID, LicensedStudents: -1}); err == nil {
		t.Fatal("licença negativa aceita")
	}
	bad := core
	bad.Terms.Pricing = "credito"
	if _, err := h.svc.UpdatePlan(h.ctx, core.ID, bad); err == nil || !strings.Contains(err.Error(), "plano") {
		t.Fatalf("modelo inválido = %v", err)
	}
	_ = commercialplan.Monthly
}
