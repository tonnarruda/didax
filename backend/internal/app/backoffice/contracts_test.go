package backoffice_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type contractHarness struct {
	repo  *memrepo.Repo
	clock *sys.FixedClock
	svc   *backoffice.Service
	ctx   context.Context
}

// newContractHarness monta o backoffice com os planos do DIDAX-COM-001
// (Core R$ 4,90/aluno com mínimo de R$ 990; Gestão R$ 7,90 com R$ 1.490) e
// as condições padrão (implantação R$ 1.500, à vista 8%, piloto 3 × 50%).
func newContractHarness(t *testing.T, at time.Time) *contractHarness {
	t.Helper()
	repo := memrepo.New()
	h := &contractHarness{repo: repo, clock: &sys.FixedClock{T: at}}
	h.svc = backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Audit: repo, Clock: h.clock,
		IDs: sys.NewIDGen(), Proposals: repo, Contracts: repo, Modules: repo, Records: repo, Students: repo})
	h.ctx = backoffice.WithOperator(context.Background(), backoffice.OperatorRef{ID: "opr_1", Email: "ops@didax.test", Name: "Operação"})
	sc, err := school.New("sch_a", "Escola A", at)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSchool(h.ctx, sc); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.EnsurePlanSeed(h.ctx); err != nil {
		t.Fatal(err)
	}
	return h
}

// acceptedProposal grava e aceita uma proposta por aluno.
func (h *contractHarness) acceptedProposal(t *testing.T, students int, terms func(*proposal.Terms)) *backoffice.ProposalView {
	t.Helper()
	tm := proposal.Terms{Mode: proposal.ModePerStudent, Package: school.PackageCore, Students: students, Months: 12, ValidUntil: "2026-12-31"}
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

// flatPrices põe o Core a R$ 24,00 por aluno, sem mínimo nem implantação:
// 100 alunos = R$ 2.400 por mês, para contas redondas nos testes de
// mensalidade.
func (h *contractHarness) flatPrices(t *testing.T) {
	t.Helper()
	p, err := h.svc.FindPlan(h.ctx, "plan_core")
	if err != nil {
		t.Fatal(err)
	}
	p.PricePerStudentCents, p.MinimumCents = 2_400, 0
	if _, err := h.svc.UpdatePlan(h.ctx, p.ID, *p); err != nil {
		t.Fatal(err)
	}
	tb, _ := h.svc.PriceTable(h.ctx)
	tb.SetupFeeCents = 0
	if _, err := h.svc.SavePriceTable(h.ctx, tb, tb.Version); err != nil {
		t.Fatal(err)
	}
}

// activeStudents cadastra n alunos ativos na escola.
func (h *contractHarness) activeStudents(t *testing.T, n int) {
	t.Helper()
	for i := range n {
		if err := h.repo.InsertStudent(h.ctx, &student.Student{ID: fmt.Sprintf("stu_%d", i), TenantID: "sch_a", Name: fmt.Sprintf("Aluno %d", i),
			Status: student.StatusActive, CreatedAt: h.clock.T}); err != nil {
			t.Fatal(err)
		}
	}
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

// T-01: aplicar a proposta aceita cria o contrato por aluno com o preço do
// plano, a implantação na primeira mensalidade, professores ilimitados e os
// módulos do nível; o Letramento ligado à parte continua ligado.
func TestApplyProposalCreatesContractAndAppliesToSchool(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	sc, _ := h.repo.FindSchool(h.ctx, "sch_a")
	sc.TeacherLimit, sc.Modules = 5, school.LetramentoModules()
	if err := h.repo.UpdateSchool(h.ctx, sc); err != nil {
		t.Fatal(err)
	}
	p := h.acceptedProposal(t, 400, func(tm *proposal.Terms) { tm.Package = school.PackageGestao })
	if p.Terms.PlanID != "plan_gestao" || p.Terms.StudentPriceCents != 790 || p.Totals.MonthlyCents != 316_000 || p.Totals.SetupFeeCents != 150_000 {
		t.Fatalf("proposta: %+v %+v", p.Terms, p.Totals)
	}
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-03-01", 0)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current == nil || v.Current.Students != 400 || v.Current.MonthlyCents != 316_000 || v.Current.BillingDay != contract.DefaultBillingDay {
		t.Fatalf("contrato: %+v", v.Current)
	}
	if v.Charges[0].AmountCents != 316_000+150_000 || v.Charges[1].AmountCents != 316_000 {
		t.Fatalf("implantação na primeira mensalidade: %d %d", v.Charges[0].AmountCents, v.Charges[1].AmountCents)
	}
	sc, _ = h.repo.FindSchool(h.ctx, "sch_a")
	if sc.TeacherLimit != 0 || !sc.HasModule(school.ModuleDiagnostico) || !sc.HasModule(school.ModuleFluenciaLeitora) || !sc.HasModule(school.ModulePlanejamento) {
		t.Fatalf("escola: limite %d módulos %v", sc.TeacherLimit, sc.Modules)
	}
	if len(v.Divergences) != 0 {
		t.Fatalf("sem divergência depois de aplicar: %+v", v.Divergences)
	}
	terms, _ := h.svc.SchoolTerms(h.ctx, "sch_a")
	if terms.PlanID != "plan_gestao" || terms.LicensedStudents != 400 {
		t.Fatalf("termos 2.0: %+v", terms)
	}
	got, _ := h.svc.Proposal(h.ctx, p.ID)
	if got.ContractID != v.Current.ID || got.Customer.SchoolID != "sch_a" {
		t.Fatalf("proposta não vinculada: %+v", got.Proposal)
	}
	if h.audit(t, operator.ActionContractCreate) != 1 {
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
		Terms: proposal.Terms{Mode: proposal.ModePerStudent, Package: school.PackageCore, Students: 100, Months: 12, ValidUntil: "2026-12-31"}})
	if _, err := h.svc.ApplyProposal(h.ctx, draft.ID, draft.Version, "sch_a", "", 0); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("rascunho devia dar 409: %v", err)
	}
	// Outra proposta aceita para escola que já tem contrato: 409 (editar em vez disso).
	p3 := h.acceptedProposal(t, 3, nil)
	if _, err := h.svc.ApplyProposal(h.ctx, p3.ID, p3.Version, "sch_a", "", 0); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("escola com contrato devia dar 409: %v", err)
	}
}

// T-03: mudar os alunos recalcula o mensal pelo preço do plano, nunca abaixo
// do mínimo; a versão lida errada é 409.
func TestUpdateContractStudents(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 400, nil)
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	n := 500
	v, _, err = h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{Students: &n}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current.Version != 2 || v.Current.MonthlyCents != 245_000 {
		t.Fatalf("500 alunos: %+v", v.Current)
	}
	if _, _, err := h.svc.UpdateContract(h.ctx, "sch_a", 1, contract.Edit{Students: &n}, "", false); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha devia dar 409: %v", err)
	}
	few := 50
	v, _, err = h.svc.UpdateContract(h.ctx, "sch_a", 2, contract.Edit{Students: &few}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current.MonthlyCents != 99_000 || len(v.Versions) != 3 {
		t.Fatalf("mínimo: %d, versões %d", v.Current.MonthlyCents, len(v.Versions))
	}
}

// A cobrança é por aluno ativo (DIDAX-COM-001 §5): mais alunos ativos no
// cadastro do que no contrato aparece como divergência.
func TestActiveStudentsAboveContractShowsDivergence(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 3, nil)
	if _, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "", 0); err != nil {
		t.Fatal(err)
	}
	h.activeStudents(t, 3)
	if v, _ := h.svc.SchoolContract(h.ctx, "sch_a"); len(v.Divergences) != 0 || v.ActiveStudents != 3 {
		t.Fatalf("3 de 3: %+v", v.Divergences)
	}
	if err := h.repo.InsertStudent(h.ctx, &student.Student{ID: "stu_x", TenantID: "sch_a", Name: "X", Status: student.StatusActive}); err != nil {
		t.Fatal(err)
	}
	v, _ := h.svc.SchoolContract(h.ctx, "sch_a")
	if len(v.Divergences) != 1 || v.Divergences[0].Field != "alunos" || v.Divergences[0].Contract != "3" || v.Divergences[0].School != "4" {
		t.Fatalf("divergência: %+v", v.Divergences)
	}
}

// Escola-piloto: implantação isenta e os 3 primeiros meses com 50%.
func TestPilotContractCharges(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 400, func(tm *proposal.Terms) { tm.Pilot = true })
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-03-01", 0)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current.SetupFeeCents != 0 || v.Charges[0].AmountCents != 98_000 || v.Charges[2].AmountCents != 98_000 || v.Charges[3].AmountCents != 196_000 {
		t.Fatalf("piloto: %+v", v.Charges[:4])
	}
}

// SPEC-026 T-02: valor fechado anual gera uma mensalidade por ciclo de 12
// meses, todas já na criação.
func TestAnnualContractCharges(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 5, func(tm *proposal.Terms) {
		tm.Mode, tm.FixedPeriod, tm.FixedCents, tm.Months = proposal.ModeFixed, proposal.PeriodYear, 1_200_000, 24
	})
	// Valor fechado anual também paga a implantação, na primeira cobrança.
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-01-01", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Charges) != 2 || v.Charges[0].AmountCents != 1_200_000+150_000 || v.Charges[1].AmountCents != 1_200_000 || v.Charges[1].Period != "2027-01" {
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

// Atalho "Cadastrar contrato": cliente que fechou fora do sistema. A
// proposta nasce aceita e marcada Direct, o contrato sai dela e a escola
// recebe os números; erro de data não deixa proposta órfã; segunda vez é 409.
func TestRegisterContractDirect(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	fixed := proposal.Terms{Mode: proposal.ModeFixed, Package: school.PackageCore,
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
	if v.Current == nil || v.Current.MonthlyCents != 150_000 || v.Current.BillingDay != 5 || v.Current.EndsOn != "2027-02-28" {
		t.Fatalf("contrato: %+v", v.Current)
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

// Gerar contrato para cliente sem cadastro (lead): a escola nasce com os
// dados da proposta, no nível dela, com organização, e recebe o contrato.
// Erro de data não deixa escola criada para trás.
func TestApplyProposalToNewSchool(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p, err := h.svc.CreateProposal(h.ctx, backoffice.ProposalInput{
		Customer: proposal.Customer{Name: "Colégio Monteiro Lobato", City: "Fortaleza", UF: "CE", ContactName: "Rita", ContactEmail: "rita@ml.edu.br"},
		Terms:    proposal.Terms{Mode: proposal.ModePerStudent, Package: school.PackageGestao, Students: 300, Months: 12, ValidUntil: "2026-12-31"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if p, err = h.svc.SetProposalStatus(h.ctx, p.ID, p.Version, proposal.StatusSent); err != nil {
		t.Fatal(err)
	}
	if p, err = h.svc.SetProposalStatus(h.ctx, p.ID, p.Version, proposal.StatusAccepted); err != nil {
		t.Fatal(err)
	}
	profile := school.Profile{Name: "Colégio Monteiro Lobato", LegalName: "Colégio Monteiro Lobato Ltda", CNPJ: "11222333000181",
		Address: school.Address{CEP: "60000000", Street: "Rua A", Number: "10", District: "Centro", City: "Fortaleza", UF: "CE"},
		Contact: school.Contact{Name: "Rita", Email: "rita@ml.edu.br", Phone: "85999990000"}}
	if _, err := h.svc.ApplyProposalToNewSchool(h.ctx, p.ID, p.Version, "", profile, "31/03/2026", 10); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("data inválida devia dar 422: %v", err)
	}
	if _, err := h.repo.FindSchool(h.ctx, "sch_colegio-monteiro-lobato"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("erro deixou escola criada: %v", err)
	}
	incomplete := profile
	incomplete.CNPJ = ""
	if _, err := h.svc.ApplyProposalToNewSchool(h.ctx, p.ID, p.Version, "", incomplete, "2026-03-01", 10); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("cadastro incompleto devia dar 422: %v", err)
	}
	v, err := h.svc.ApplyProposalToNewSchool(h.ctx, p.ID, p.Version, "", profile, "2026-03-01", 10)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := h.repo.FindSchool(h.ctx, v.SchoolID)
	if err != nil || sc.ID != "sch_colegio-monteiro-lobato" || sc.Address.City != "Fortaleza" || sc.Contact.Email != "rita@ml.edu.br" || !sc.HasModule(school.ModuleDiagnostico) {
		t.Fatalf("escola: %+v %v", sc, err)
	}
	if v.Current == nil || v.Current.Students != 300 || v.Current.MonthlyCents != 237_000 {
		t.Fatalf("contrato: %+v", v.Current)
	}
	got, _ := h.svc.Proposal(h.ctx, p.ID)
	if got.Customer.SchoolID != sc.ID || got.ContractID != v.Current.ID {
		t.Fatalf("proposta: %+v", got.Proposal)
	}
	if _, err := h.svc.ApplyProposalToNewSchool(h.ctx, p.ID, got.Version, "", profile, "2026-03-01", 10); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segunda vez devia dar 409: %v", err)
	}
}
