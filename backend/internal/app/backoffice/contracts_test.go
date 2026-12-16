package backoffice_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type contractHarness struct {
	repo  *memrepo.Repo
	clock *sys.FixedClock
	svc   *backoffice.Service
	ctx   context.Context
}

func newContractHarness(t *testing.T, at time.Time) *contractHarness {
	t.Helper()
	repo := memrepo.New()
	h := &contractHarness{repo: repo, clock: &sys.FixedClock{T: at}}
	h.svc = backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Audit: repo, Clock: h.clock,
		IDs: sys.NewIDGen(), Proposals: repo, Contracts: repo, Modules: repo})
	h.ctx = backoffice.WithOperator(context.Background(), backoffice.OperatorRef{ID: "opr_1", Email: "ops@didax.test", Name: "Operação"})
	sc, err := school.New("sch_a", "Escola A", at)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSchool(h.ctx, sc); err != nil {
		t.Fatal(err)
	}
	return h
}

// acceptedProposal grava e aceita uma proposta por professor.
func (h *contractHarness) acceptedProposal(t *testing.T, teachers int, terms func(*proposal.Terms)) *backoffice.ProposalView {
	t.Helper()
	if _, err := h.svc.SavePriceTable(h.ctx, proposal.PriceTable{Levels: map[string]int64{school.PackageCore: 24_000, school.PackageGestao: 30_000},
		Letramento: 5_000, CreditsPerTeacher: 200, BRLPerUSDCents: 600}, 0); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatal(err)
	}
	tm := proposal.Terms{Mode: proposal.ModePerTeacher, Package: school.PackageCore, Teachers: teachers, CreditsPerTeacher: 200,
		Months: 12, ValidUntil: "2026-12-31"}
	if terms != nil {
		terms(&tm)
	}
	p, err := h.svc.CreateProposal(h.ctx, backoffice.ProposalInput{Customer: proposal.Customer{Name: "Escola A"}, Terms: tm})
	if err != nil {
		t.Fatal(err)
	}
	if p, err = h.svc.SetProposalStatus(h.ctx, p.ID, p.Version, proposal.StatusSent); err != nil {
		t.Fatal(err)
	}
	if p, err = h.svc.SetProposalStatus(h.ctx, p.ID, p.Version, proposal.StatusAccepted); err != nil {
		t.Fatal(err)
	}
	return p
}

func (h *contractHarness) audit(t *testing.T, action string) int {
	t.Helper()
	list, err := h.repo.ListAudit(h.ctx, ports.AuditFilter{})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range list {
		if e.Action == action {
			n++
		}
	}
	return n
}

// T-01: aplicar a proposta aceita grava vagas, franquia (200 × vagas),
// liberação padrão e módulos na escola, e vincula a proposta.
func TestApplyProposalCreatesContractAndAppliesToSchool(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 12, func(tm *proposal.Terms) { tm.Package = school.PackageGestao })
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current == nil || v.Current.Teachers != 12 || v.Current.Franchise() != 2400 || v.Current.BillingDay != contract.DefaultBillingDay {
		t.Fatalf("contrato: %+v", v.Current)
	}
	sc, _ := h.repo.FindSchool(h.ctx, "sch_a")
	if sc.TeacherLimit != 12 || sc.CreditsMonthly != 2400 || sc.TeacherCredits != 200 || !sc.HasModule(school.ModuleGestao) {
		t.Fatalf("escola: limite %d franquia %d padrão %d módulos %v", sc.TeacherLimit, sc.CreditsMonthly, sc.TeacherCredits, sc.Modules)
	}
	if len(v.Divergences) != 0 {
		t.Fatalf("sem divergência depois de aplicar: %+v", v.Divergences)
	}
	got, _ := h.svc.Proposal(h.ctx, p.ID)
	if got.ContractID != v.Current.ID || got.Customer.SchoolID != "sch_a" {
		t.Fatalf("proposta não vinculada: %+v", got.Proposal)
	}
	if h.audit(t, operator.ActionContractCreate) != 1 || h.audit(t, operator.ActionContractApply) != 1 {
		t.Fatal("auditoria do contrato")
	}
}

// T-02: aplicar de novo, ou aplicar proposta que não está aceita, é 409.
func TestApplyProposalConflicts(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 2, nil)
	if _, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0); err != nil {
		t.Fatal(err)
	}
	p2, _ := h.svc.Proposal(h.ctx, p.ID)
	if _, err := h.svc.ApplyProposal(h.ctx, p.ID, p2.Version, "sch_a", "", 0); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reaplicar devia dar 409: %v", err)
	}
	draft, _ := h.svc.CreateProposal(h.ctx, backoffice.ProposalInput{Customer: proposal.Customer{Name: "B"},
		Terms: proposal.Terms{Mode: proposal.ModePerTeacher, Package: school.PackageCore, Teachers: 1, CreditsPerTeacher: 200, Months: 12, ValidUntil: "2026-12-31"}})
	if _, err := h.svc.ApplyProposal(h.ctx, draft.ID, draft.Version, "sch_a", "", 0); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("rascunho devia dar 409: %v", err)
	}
	// Outra proposta aceita para escola que já tem contrato: 409 (editar em vez disso).
	p3 := h.acceptedProposal(t, 3, nil)
	if _, err := h.svc.ApplyProposal(h.ctx, p3.ID, p3.Version, "sch_a", "", 0); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("escola com contrato devia dar 409: %v", err)
	}
}

// T-03 e T-04: reduzir vagas reduz a franquia só no mês seguinte; aumentar
// vale já; a versão lida errada é 409.
func TestUpdateContractSchedulesReduction(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 12, nil)
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	ten := 10
	v, err = h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{Teachers: &ten})
	if err != nil {
		t.Fatal(err)
	}
	if v.Current.Version != 2 || v.CreditsMonthly != 2400 || v.CreditsMonthlyNext != 2000 || v.CreditsNextPeriod != "2026-04" {
		t.Fatalf("redução agendada: %+v", v)
	}
	if len(v.Divergences) != 0 {
		t.Fatalf("redução agendada não é divergência: %+v", v.Divergences)
	}
	sc, _ := h.repo.FindSchool(h.ctx, "sch_a")
	if m, _ := sc.CreditsAt("2026-04"); m != 2000 || sc.TeacherLimit != 10 {
		t.Fatalf("abril: %d, limite %d", m, sc.TeacherLimit)
	}
	if _, err := h.svc.UpdateContract(h.ctx, "sch_a", 1, contract.Edit{Teachers: &ten}); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha devia dar 409: %v", err)
	}
	twelve := 12
	v, err = h.svc.UpdateContract(h.ctx, "sch_a", 2, contract.Edit{Teachers: &twelve})
	if err != nil {
		t.Fatal(err)
	}
	if v.CreditsMonthly != 2400 || v.CreditsNextPeriod != "" {
		t.Fatalf("aumento vale já e cancela a redução: %+v", v)
	}
	if len(v.Versions) != 3 {
		t.Fatalf("três versões: %d", len(v.Versions))
	}
}

// T-08: mudar a franquia à mão aparece como divergência do contrato.
func TestManualChangeShowsDivergence(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 2, nil)
	if _, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.SetSchoolCredits(h.ctx, "sch_a", 999, school.CreditsActive); err != nil {
		t.Fatal(err)
	}
	v, _ := h.svc.SchoolContract(h.ctx, "sch_a")
	if len(v.Divergences) != 1 || v.Divergences[0].Field != "franquia" || v.Divergences[0].School != "999" {
		t.Fatalf("divergência: %+v", v.Divergences)
	}
}

// QA da SPEC-024 (TC-04): ajuste manual depois de uma redução agendada
// cancela o agendamento; senão, a virada do mês desfaria o ajuste sozinha.
func TestManualChangeCancelsScheduledReduction(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 12, nil)
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	ten := 10
	if _, err := h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{Teachers: &ten}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.SetSchoolCredits(h.ctx, "sch_a", 999, school.CreditsActive); err != nil {
		t.Fatal(err)
	}
	sc, _ := h.repo.FindSchool(h.ctx, "sch_a")
	if m, _ := sc.CreditsAt("2026-04"); m != 999 || sc.CreditsNextPeriod != "" {
		t.Fatalf("abril devia seguir o ajuste manual (999), veio %d, agendado %q", m, sc.CreditsNextPeriod)
	}
	v, _ = h.svc.SchoolContract(h.ctx, "sch_a")
	if len(v.Divergences) != 1 || v.Divergences[0].Field != "franquia" || v.Divergences[0].Contract != "2000" {
		t.Fatalf("divergência: %+v", v.Divergences)
	}
}

// T-09 e T-09b: cobranças geradas na leitura; vencidas deixam a escola em
// atraso; pagar e desfazer mudam a situação e entram na auditoria.
func TestChargesAndFinance(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 1, nil)
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-01-15", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Charges) != 3 || v.Finance != contract.FinanceOverdue {
		t.Fatalf("jan, fev e mar; jan e fev vencidas: %d %s", len(v.Charges), v.Finance)
	}
	if v.Charges[0].Status != contract.ChargeOverdue || v.Charges[2].Status != contract.ChargeOpen {
		t.Fatalf("situações: %+v", v.Charges)
	}
	for _, ch := range v.Charges[:2] {
		if v, err = h.svc.SetChargePaid(h.ctx, "sch_a", ch.ID, "2026-03-04", "boleto"); err != nil {
			t.Fatal(err)
		}
	}
	if v.Finance != contract.FinanceOK {
		t.Fatalf("pagas: %s", v.Finance)
	}
	if v, err = h.svc.ClearChargePaid(h.ctx, "sch_a", v.Charges[0].ID); err != nil || v.Finance != contract.FinanceOverdue {
		t.Fatalf("desfazer: %s %v", v.Finance, err)
	}
	if h.audit(t, operator.ActionChargePaid) != 2 || h.audit(t, operator.ActionChargeUnpaid) != 1 {
		t.Fatal("auditoria das cobranças")
	}
	if _, err := h.svc.SetChargePaid(h.ctx, "sch_a", "nao_existe", "2026-03-04", ""); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("cobrança inexistente: %v", err)
	}
	if _, err := h.svc.SetChargePaid(h.ctx, "sch_a", v.Charges[0].ID, "04/03/2026", ""); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("data inválida: %v", err)
	}
	// Mês seguinte: uma cobrança nova; as antigas não são regeradas.
	h.clock.T = time.Date(2026, 4, 2, 12, 0, 0, 0, time.UTC)
	v, _ = h.svc.SchoolContract(h.ctx, "sch_a")
	if len(v.Charges) != 4 || v.Charges[1].PaidOn != "2026-03-04" {
		t.Fatalf("abril: %+v", v.Charges)
	}
	// Lista de escolas: situação e contrato.
	list, err := h.svc.ListSchoolStats(h.ctx)
	if err != nil || len(list) != 1 || list[0].Billing == nil || list[0].Billing.Finance != contract.FinanceOverdue {
		t.Fatalf("lista: %+v %v", list, err)
	}
}

// T-09c: valor fechado anual gera uma cobrança por ciclo de 12 meses.
func TestAnnualContractCharges(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 5, func(tm *proposal.Terms) {
		tm.Mode, tm.FixedPeriod, tm.FixedCents, tm.Months = proposal.ModeFixed, proposal.PeriodYear, 1_200_000, 24
	})
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-01-01", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Charges) != 1 || v.Charges[0].AmountCents != 1_200_000 {
		t.Fatalf("anual: %+v", v.Charges)
	}
}

// Escola sem contrato: aba vazia, situação "sem contrato".
func TestSchoolWithoutContract(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	v, err := h.svc.SchoolContract(h.ctx, "sch_a")
	if err != nil || v.Current != nil || v.Finance != contract.FinanceNoContract || len(v.Charges) != 0 {
		t.Fatalf("sem contrato: %+v %v", v, err)
	}
	list, _ := h.svc.ListSchoolStats(h.ctx)
	if list[0].Billing != nil || list[0].Onboarding != backoffice.OnboardingDirection {
		t.Fatalf("lista: %+v", list[0])
	}
}

// EX-03: a aba IA da escola traz a margem do mês: valor mensal do contrato
// menos o custo de IA do mês no câmbio do contrato. Uso de outro mês ou de
// outra escola não entra; escola sem contrato não tem margem.
func TestSchoolCreditsMargin(t *testing.T) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	h := newContractHarness(t, at)
	p := h.acceptedProposal(t, 8, nil)
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	calls := []ports.AICall{
		{TenantID: "sch_a", Feature: usage.FeaturePlanGenerate, Model: "m", OK: true, At: at, CostMicroUSD: 1_500_000, Priced: true},
		{TenantID: "sch_a", Feature: usage.FeaturePlanGenerate, Model: "m", OK: true, At: at.AddDate(0, 0, -5), CostMicroUSD: 500_000, Priced: true},
		{TenantID: "sch_a", Feature: usage.FeaturePlanGenerate, Model: "m", OK: true, At: at.AddDate(0, -1, 0), CostMicroUSD: 9_000_000, Priced: true},
		{TenantID: "sch_b", Feature: usage.FeaturePlanGenerate, Model: "m", OK: true, At: at, CostMicroUSD: 7_000_000, Priced: true},
	}
	for _, c := range calls {
		if err := h.repo.RecordAICall(h.ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	svc := backoffice.New(backoffice.Deps{Users: h.repo, Schools: h.repo, Classes: h.repo, Audit: h.repo, Clock: h.clock,
		IDs: sys.NewIDGen(), Contracts: h.repo, Usage: h.repo,
		Credits: appcredits.New(h.repo, h.repo, h.repo, h.clock, sys.NewIDGen(), nil)})
	sc, err := svc.SchoolCredits(h.ctx, "sch_a")
	if err != nil {
		t.Fatal(err)
	}
	m := sc.Margin
	// US$ 2,00 no mês × R$ 6,00 = R$ 12,00.
	if m == nil || m.RevenueCents != v.Current.MonthlyCents || m.CostMicroUSD != 2_000_000 || m.CostCents != 1_200 ||
		m.MarginCents != v.Current.MonthlyCents-1_200 || m.BRLPerUSDCents != 600 {
		t.Fatalf("margem = %+v (mensal %d)", m, v.Current.MonthlyCents)
	}

	other, err := school.New("sch_b", "Escola B", at)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.InsertSchool(h.ctx, other); err != nil {
		t.Fatal(err)
	}
	if sc, err := svc.SchoolCredits(h.ctx, "sch_b"); err != nil || sc.Margin != nil {
		t.Fatalf("escola sem contrato: margem %+v, err %v", sc, err)
	}
}

// Atalho "Cadastrar contrato": cliente que fechou fora do sistema. A
// proposta nasce aceita e marcada Direct, o contrato sai dela e a escola
// recebe os números; erro de data não deixa proposta órfã; segunda vez é 409.
func TestRegisterContractDirect(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	fixed := proposal.Terms{Mode: proposal.ModeFixed, Package: school.PackageCore, Teachers: 8, CreditsPerTeacher: 200,
		FixedCents: 150_000, FixedPeriod: proposal.PeriodMonth, Months: 12}

	if _, err := h.svc.RegisterContract(h.ctx, "sch_a", fixed, "2026-13-01", 10); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("data inválida devia dar 422: %v", err)
	}
	if list, _ := h.svc.Proposals(h.ctx); len(list) != 0 {
		t.Fatalf("erro não pode deixar proposta: %d", len(list))
	}
	noValue := fixed
	noValue.FixedCents = 0
	if _, err := h.svc.RegisterContract(h.ctx, "sch_a", noValue, "", 10); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem valor devia dar 422: %v", err)
	}

	v, err := h.svc.RegisterContract(h.ctx, "sch_a", fixed, "2026-03-01", 5)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current == nil || v.Current.MonthlyCents != 150_000 || v.Current.Franchise() != 1600 || v.Current.BillingDay != 5 || v.Current.EndsOn != "2027-02-28" {
		t.Fatalf("contrato: %+v", v.Current)
	}
	sc, _ := h.repo.FindSchool(h.ctx, "sch_a")
	if sc.TeacherLimit != 8 || sc.CreditsMonthly != 1600 || sc.TeacherCredits != 200 {
		t.Fatalf("escola: %d %d %d", sc.TeacherLimit, sc.CreditsMonthly, sc.TeacherCredits)
	}
	p, err := h.svc.Proposal(h.ctx, v.Current.ProposalID)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Direct || p.Status != proposal.StatusAccepted || p.ContractID != v.Current.ID || p.Customer.SchoolID != "sch_a" || p.Customer.Name != "Escola A" {
		t.Fatalf("proposta de origem: %+v", p.Proposal)
	}
	if h.audit(t, operator.ActionProposalCreate) != 1 || h.audit(t, operator.ActionContractCreate) != 1 {
		t.Fatal("auditoria")
	}
	if _, err := h.svc.RegisterContract(h.ctx, "sch_a", fixed, "", 10); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("escola com contrato devia dar 409: %v", err)
	}
	if _, err := h.svc.RegisterContract(h.ctx, "sch_x", fixed, "", 10); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola inexistente devia dar 404: %v", err)
	}
}
