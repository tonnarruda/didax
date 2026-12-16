package backoffice

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Contrato da escola e billing (SPEC-024 CT, BL, CP-01..CP-03).

func (s *Service) contractStore() error {
	if s.contracts == nil {
		return lessonplan.Internal("contratos indisponíveis", nil)
	}
	return nil
}

func (s *Service) operatorName(ctx context.Context) string {
	op := OperatorFrom(ctx)
	if op.Name != "" {
		return op.Name
	}
	if op.Email != "" {
		return op.Email
	}
	return MigrationOperator
}

// Divergence é um número da escola diferente do contrato vigente (CT-04).
type Divergence struct {
	Field    string // vagas | franquia | creditos_por_professor | modulos
	Contract string
	School   string
}

// ChargeView é a cobrança com a situação no dia.
type ChargeView struct {
	contract.Charge
	Status string
}

// ContractView é a aba Contrato da escola.
type ContractView struct {
	SchoolID string
	Current  *contract.Contract
	Versions []contract.Contract
	Charges  []ChargeView
	Finance  string
	// Expired e Expiring: vigência (CT-07).
	Expired  bool
	Expiring bool
	// Divergences: o que a escola tem diferente do contrato (CT-04).
	Divergences []Divergence
	// Franquia que vale no mês e a redução agendada (CP-02).
	CreditsMonthly     int
	CreditsMonthlyNext int
	CreditsNextPeriod  string
	Today              string
}

// ApplyProposal aplica a proposta aceita a uma escola: cria o contrato e
// grava na escola vagas, franquia, liberação padrão por professor e módulos
// (CT-02, CT-03). base é a versão da proposta lida pelo operador.
func (s *Service) ApplyProposal(ctx context.Context, proposalID string, base int, schoolID, startsOn string, billingDay int) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	p, err := s.proposals.GetProposal(ctx, proposalID)
	if err != nil {
		return nil, err
	}
	if p.Status != proposal.StatusAccepted {
		return nil, lessonplan.Conflict("só a proposta aceita pode virar contrato")
	}
	if p.ContractID != "" {
		return nil, lessonplan.Conflict("esta proposta já foi aplicada a uma escola")
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if _, err := s.contracts.CurrentContract(ctx, sc.ID); err == nil {
		return nil, lessonplan.Conflict("a escola já tem contrato vigente: edite o contrato em vez de aplicar outra proposta")
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	c, err := contract.FromProposal(*p, sc.ID, startsOn, billingDay, s.today())
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	c.ID, c.CreatedBy, c.CreatedAt = s.ids.NewID("ctr"), s.operatorName(ctx), now

	// A proposta é marcada antes: se outra pessoa aplicou ao mesmo tempo, a
	// versão dela barra esta (409) sem contrato pela metade.
	p.ContractID, p.Customer.SchoolID, p.UpdatedAt = c.ID, sc.ID, now
	if err := s.proposals.UpdateProposal(ctx, p, base); err != nil {
		return nil, err
	}
	if err := s.contracts.InsertContract(ctx, &c); err != nil {
		p.ContractID = ""
		_ = s.proposals.UpdateProposal(ctx, p, p.Version)
		return nil, err
	}
	detail := fmt.Sprintf("contrato da proposta %s: %d vagas, %d créditos por professor, %s por mês, de %s a %s",
		proposal.NumberLabel(p.Number), c.Teachers, c.CreditsPerTeacher, brl(c.MonthlyCents), c.StartsOn, c.EndsOn)
	if err := s.record(ctx, operator.ActionContractCreate, sc.ID, c.ID, detail); err != nil {
		return nil, err
	}
	if err := s.applyContract(ctx, sc.ID, c); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, sc.ID)
}

// UpdateContract grava uma versão nova do contrato vigente (CT-05). base é a
// versão lida pelo operador: 409 se outra pessoa salvou antes.
func (s *Service) UpdateContract(ctx context.Context, schoolID string, base int, e contract.Edit) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	cur, err := s.contracts.CurrentContract(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if cur.Version != base {
		return nil, contract.VersionConflict()
	}
	next, err := cur.Apply(e)
	if err != nil {
		return nil, err
	}
	next.CreatedBy, next.CreatedAt = s.operatorName(ctx), s.clock.Now()
	if err := s.contracts.ReplaceContract(ctx, &next); err != nil {
		return nil, err
	}
	if err := s.record(ctx, operator.ActionContractUpdate, schoolID, next.ID,
		fmt.Sprintf("contrato v%d → v%d: %s", cur.Version, next.Version, contract.Diff(*cur, next))); err != nil {
		return nil, err
	}
	if err := s.applyContract(ctx, schoolID, next); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// applyContract grava na escola os números do contrato (CT-03): limite de
// professores, franquia (aumento já, redução no mês seguinte, CP-02),
// liberação padrão por professor (CP-03) e módulos. Cada mudança fica na
// auditoria pelos caminhos que já existem.
func (s *Service) applyContract(ctx context.Context, schoolID string, c contract.Contract) error {
	if c.Teachers > school.MaxTeacherLimit {
		return lessonplan.Invalid("vagas acima do limite de professores", lessonplan.FieldError{Field: "teachers", Reason: "out_of_range"})
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	current := credits.Period(now)
	next := credits.Period(now.AddDate(0, 1, 0))
	beforeMonthly, _ := sc.CreditsAt(current)
	beforeNext, beforeNextPeriod := sc.CreditsMonthlyNext, sc.CreditsNextPeriod
	beforeLimit, beforeDefault := sc.TeacherLimit, sc.TeacherCredits

	sc.TeacherLimit = c.Teachers
	sc.TeacherCredits = c.CreditsPerTeacher
	sc.ScheduleCredits(c.Franchise(), current, next)
	if err := sc.Validate(); err != nil {
		return err
	}
	sc.UpdatedAt = now
	if err := s.schools.UpdateSchool(ctx, sc); err != nil {
		return err
	}
	var changes []string
	if beforeLimit != sc.TeacherLimit {
		changes = append(changes, fmt.Sprintf("limite de professores %s → %d", limitLabel(beforeLimit), sc.TeacherLimit))
	}
	if beforeDefault != sc.TeacherCredits {
		changes = append(changes, fmt.Sprintf("liberação padrão por professor %d → %d", beforeDefault, sc.TeacherCredits))
	}
	if afterMonthly, _ := sc.CreditsAt(current); afterMonthly != beforeMonthly {
		changes = append(changes, fmt.Sprintf("franquia mensal %d → %d", beforeMonthly, afterMonthly))
	}
	if sc.CreditsNextPeriod != beforeNextPeriod || sc.CreditsMonthlyNext != beforeNext {
		if sc.CreditsNextPeriod != "" {
			changes = append(changes, fmt.Sprintf("franquia %d a partir de %s", sc.CreditsMonthlyNext, sc.CreditsNextPeriod))
		} else if beforeNextPeriod != "" {
			changes = append(changes, "redução agendada cancelada")
		}
	}
	if len(changes) > 0 {
		if err := s.record(ctx, operator.ActionContractApply, schoolID, c.ID, strings.Join(changes, "; ")); err != nil {
			return err
		}
	}
	s.warnTeacherLimit(ctx, schoolID)
	if mods := c.Modules(); !sameModules(sc.EnabledModules(), mods) && s.modules != nil {
		if _, err := s.SetSchoolModules(ctx, schoolID, mods, sc.ModulesVersion); err != nil {
			return fmt.Errorf("contrato aplicado, mas trocar os módulos falhou: %w", err)
		}
	}
	return nil
}

// SchoolContract devolve a aba Contrato: versão vigente, versões anteriores,
// cobranças (geradas na leitura, BL-01), situação financeira (CT-06), vigência
// (CT-07) e divergências (CT-04).
func (s *Service) SchoolContract(ctx context.Context, schoolID string) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	today := s.today()
	period := credits.Period(s.clock.Now())
	out := &ContractView{SchoolID: sc.ID, Today: today, Finance: contract.FinanceNoContract,
		CreditsMonthlyNext: sc.CreditsMonthlyNext, CreditsNextPeriod: sc.CreditsNextPeriod}
	out.CreditsMonthly, _ = sc.CreditsAt(period)
	if out.CreditsNextPeriod != "" && period >= out.CreditsNextPeriod {
		out.CreditsMonthlyNext, out.CreditsNextPeriod = 0, ""
	}
	if out.Versions, err = s.contracts.ContractVersions(ctx, sc.ID); err != nil {
		return nil, err
	}
	cur, err := s.contracts.CurrentContract(ctx, sc.ID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		out.Charges = []ChargeView{}
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	out.Current = cur
	charges, err := s.ensureCharges(ctx, *cur, today)
	if err != nil {
		return nil, err
	}
	out.Charges = make([]ChargeView, 0, len(charges))
	for _, ch := range charges {
		out.Charges = append(out.Charges, ChargeView{Charge: ch, Status: ch.Status(today)})
	}
	out.Finance = contract.Finance(true, charges, today)
	out.Expired, out.Expiring = cur.Expired(today), cur.Expiring(today)
	out.Divergences = divergences(*sc, *cur, period)
	return out, nil
}

// ensureCharges gera as cobranças que faltam e devolve as da escola.
func (s *Service) ensureCharges(ctx context.Context, c contract.Contract, today string) ([]contract.Charge, error) {
	if err := s.contracts.EnsureCharges(ctx, c.DueCharges(c.ID, today, s.clock.Now())); err != nil {
		return nil, err
	}
	return s.contracts.ListCharges(ctx, c.SchoolID)
}

func divergences(sc school.School, c contract.Contract, period string) []Divergence {
	out := []Divergence{}
	if sc.TeacherLimit != c.Teachers {
		out = append(out, Divergence{Field: "vagas", Contract: fmt.Sprint(c.Teachers), School: limitLabel(sc.TeacherLimit)})
	}
	monthly, _ := sc.CreditsAt(period)
	target := c.Franchise()
	// Redução agendada para o mês seguinte não é divergência (CP-02).
	if monthly != target && !(sc.CreditsNextPeriod != "" && sc.CreditsMonthlyNext == target) {
		out = append(out, Divergence{Field: "franquia", Contract: fmt.Sprint(target), School: fmt.Sprint(monthly)})
	}
	if sc.TeacherCredits != c.CreditsPerTeacher {
		out = append(out, Divergence{Field: "creditos_por_professor", Contract: fmt.Sprint(c.CreditsPerTeacher), School: fmt.Sprint(sc.TeacherCredits)})
	}
	if mods := c.Modules(); !sameModules(sc.EnabledModules(), mods) {
		out = append(out, Divergence{Field: "modulos", Contract: joinModules(mods), School: joinModules(sc.EnabledModules())})
	}
	return out
}

// SetChargePaid marca a cobrança como paga (BL-03).
func (s *Service) SetChargePaid(ctx context.Context, schoolID, chargeID, paidOn, note string) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	note = strings.TrimSpace(note)
	if err := contract.ValidPaid(paidOn, note); err != nil {
		return nil, err
	}
	ch, err := s.contracts.SetChargePaid(ctx, schoolID, chargeID, paidOn, note, s.operatorName(ctx))
	if err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("cobrança %s (%s) paga em %s", ch.Period, brl(ch.AmountCents), paidOn)
	if note != "" {
		detail += ": " + note
	}
	if err := s.record(ctx, operator.ActionChargePaid, schoolID, chargeID, detail); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// ClearChargePaid desfaz o pagamento (BL-03).
func (s *Service) ClearChargePaid(ctx context.Context, schoolID, chargeID string) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	ch, err := s.contracts.SetChargePaid(ctx, schoolID, chargeID, "", "", "")
	if err != nil {
		return nil, err
	}
	if err := s.record(ctx, operator.ActionChargeUnpaid, schoolID, chargeID,
		fmt.Sprintf("pagamento da cobrança %s (%s) desfeito", ch.Period, brl(ch.AmountCents))); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// SchoolBilling resume o contrato de uma escola para a lista e o painel.
type SchoolBilling struct {
	Finance  string
	Expired  bool
	Expiring bool
	EndsOn   string
	// MonthlyCents é o valor mensal do contrato; 0 sem contrato.
	MonthlyCents   int64
	BRLPerUSDCents int64
	// Cobranças do mês corrente e as vencidas em aberto.
	DueThisMonth  int64
	PaidThisMonth int64
	OverdueCents  int64
}

// billingBySchool gera as cobranças de todos os contratos vigentes e resume
// por escola. Escola sem contrato não aparece no mapa.
func (s *Service) billingBySchool(ctx context.Context) (map[string]SchoolBilling, error) {
	out := map[string]SchoolBilling{}
	if s.contracts == nil {
		return out, nil
	}
	list, err := s.contracts.CurrentContracts(ctx)
	if err != nil {
		return nil, err
	}
	today := s.today()
	month := today[:7]
	for _, c := range list {
		charges, err := s.ensureCharges(ctx, c, today)
		if err != nil {
			return nil, err
		}
		b := SchoolBilling{Finance: contract.Finance(true, charges, today), Expired: c.Expired(today),
			Expiring: c.Expiring(today), EndsOn: c.EndsOn, MonthlyCents: c.MonthlyCents, BRLPerUSDCents: c.BRLPerUSDCents}
		for _, ch := range charges {
			st := ch.Status(today)
			if ch.Period == month {
				b.DueThisMonth += ch.AmountCents
				if st == contract.ChargePaid {
					b.PaidThisMonth += ch.AmountCents
				}
			}
			if st == contract.ChargeOverdue {
				b.OverdueCents += ch.AmountCents
			}
		}
		out[c.SchoolID] = b
	}
	return out, nil
}

// FinanceValues é a ordem das situações financeiras para os filtros.
var FinanceValues = []string{contract.FinanceOK, contract.FinanceOverdue, contract.FinanceNoContract}

// ValidFinance confere um filtro de situação financeira.
func ValidFinance(v string) bool { return slices.Contains(FinanceValues, v) }

// BillingCharge é uma cobrança na visão de todas as escolas (BL-06).
type BillingCharge struct {
	ChargeView
	SchoolName string
}

// Billing lista as cobranças de todas as escolas com contrato, geradas na
// leitura, da mais antiga para a mais nova, com os totais (BL-06).
func (s *Service) Billing(ctx context.Context) ([]BillingCharge, BillingTotals, error) {
	var totals BillingTotals
	if err := s.contractStore(); err != nil {
		return nil, totals, err
	}
	billing, err := s.billingBySchool(ctx)
	if err != nil {
		return nil, totals, err
	}
	for _, b := range billing {
		totals.Contracts++
		totals.DueMonthCents += b.DueThisMonth
		totals.PaidMonthCents += b.PaidThisMonth
		totals.OverdueCents += b.OverdueCents
	}
	charges, err := s.contracts.ListCharges(ctx, "")
	if err != nil {
		return nil, totals, err
	}
	names := map[string]string{}
	today := s.today()
	out := make([]BillingCharge, 0, len(charges))
	for _, ch := range charges {
		name, ok := names[ch.SchoolID]
		if !ok {
			if sc, err := s.schools.FindSchool(ctx, ch.SchoolID); err == nil {
				name = sc.Name
			}
			names[ch.SchoolID] = name
		}
		out = append(out, BillingCharge{ChargeView: ChargeView{Charge: ch, Status: ch.Status(today)}, SchoolName: name})
	}
	slices.SortStableFunc(out, func(a, b BillingCharge) int {
		if a.DueOn != b.DueOn {
			return strings.Compare(a.DueOn, b.DueOn)
		}
		return strings.Compare(a.SchoolName, b.SchoolName)
	})
	return out, totals, nil
}

// RegisterContract é o atalho "Cadastrar contrato" da escola: para cliente
// que fechou fora do sistema, gera por trás uma proposta já aceita (Direct)
// com os termos digitados e a aplica à escola. O contrato continua nascendo
// de uma proposta (D1), então a origem não se perde e o caminho de gravação
// é o mesmo do ApplyProposal.
func (s *Service) RegisterContract(ctx context.Context, schoolID string, terms proposal.Terms, startsOn string, billingDay int) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if _, err := s.contracts.CurrentContract(ctx, sc.ID); err == nil {
		return nil, lessonplan.Conflict("a escola já tem contrato vigente: edite o contrato")
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	terms.ValidUntil = s.today()
	in := ProposalInput{
		Customer: proposal.Customer{
			SchoolID: sc.ID, Name: sc.Name, LegalName: sc.LegalName, CNPJ: sc.CNPJ, City: sc.Address.City, UF: sc.Address.UF,
			ContactName: sc.Contact.Name, ContactEmail: sc.Contact.Email, ContactPhone: sc.Contact.Phone,
		},
		Terms: terms,
	}
	now := s.clock.Now()
	p := &proposal.Proposal{ID: s.ids.NewID("prp"), Status: proposal.StatusDraft, Version: 1, Direct: true,
		CreatedBy: s.operatorName(ctx), CreatedAt: now, UpdatedAt: now}
	if err := s.fill(ctx, p, in); err != nil {
		return nil, err
	}
	if err := p.Transition(proposal.StatusSent, now); err != nil {
		return nil, err
	}
	if err := p.Transition(proposal.StatusAccepted, now); err != nil {
		return nil, err
	}
	// Confere o contrato antes de gravar a proposta: erro de data ou de
	// vencimento não deixa proposta aceita sem contrato para trás.
	if _, err := contract.FromProposal(*p, sc.ID, startsOn, billingDay, s.today()); err != nil {
		return nil, err
	}
	n, err := s.proposals.NextProposalNumber(ctx)
	if err != nil {
		return nil, err
	}
	p.Number = n
	if err := s.proposals.InsertProposal(ctx, p); err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("proposta %s registrada direto na escola %s (cliente fechou fora do sistema): %s por mês",
		proposal.NumberLabel(p.Number), sc.Name, brl(p.Terms.Compute().MonthlyCents))
	if err := s.record(ctx, operator.ActionProposalCreate, sc.ID, p.ID, detail); err != nil {
		return nil, err
	}
	return s.ApplyProposal(ctx, p.ID, p.Version, sc.ID, startsOn, billingDay)
}
