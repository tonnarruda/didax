package backoffice

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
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
	Field    string // alunos | modulos | limite_professores
	Contract string
	School   string
}

// ChargeView é a mensalidade com saldo e situação no dia (SPEC-026 MS-05).
type ChargeView struct {
	contract.ChargeState
	// PreviousPrice: mensalidade do contrato vigente com valor diferente do
	// atual, porque tinha pagamento ou ajuste quando ele mudou (ED-02).
	PreviousPrice bool
}

// EntryView é um pagamento ou ajuste do livro, com o estorno (TL-04).
type EntryView struct {
	contract.Entry
	Reversed bool
}

// ContractSummary é o resumo do topo da aba (TL-02), sobre as mensalidades
// não canceladas da escola.
type ContractSummary struct {
	ContractedCents int64
	ReceivedCents   int64
	ToReceiveCents  int64
	OverdueCents    int64
}

// ContractView é a aba Contrato da escola.
type ContractView struct {
	SchoolID string
	Current  *contract.Contract
	Versions []contract.Contract
	Charges  []ChargeView
	// Entries: pagamentos e ajustes, do mais novo para o mais antigo.
	Entries []EntryView
	Summary ContractSummary
	// LedgerVersion é o número do livro lido: pagamento, ajuste e estorno
	// mandam de volta (409 se outra pessoa lançou antes).
	LedgerVersion int
	CanRenew      bool
	Finance       string
	// Expired e Expiring: vigência (CT-07).
	Expired  bool
	Expiring bool
	// Divergences: o que a escola tem diferente do contrato (CT-04).
	Divergences []Divergence
	// ActiveStudents: alunos ativos no cadastro hoje (base da cobrança por aluno).
	ActiveStudents int
	// AIReserve: quanto considerar no saldo da Anthropic para este contrato
	// (uso pesado do DIDAX-COM-001 §4.1); nil sem contrato ou sem alunos.
	AIReserve *AIReserve
	Today     string
}

// ApplyProposal aplica a proposta aceita a uma escola: cria o contrato e
// liga os módulos do nível (CT-02, CT-03). base é a versão da proposta lida pelo operador.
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
	// Cronograma inteiro já na criação (SPEC-026 MS-01).
	if err := s.contracts.EnsureCharges(ctx, c.Schedule(now)); err != nil {
		return nil, err
	}
	if err := s.grantContractCorrections(ctx, c); err != nil {
		return nil, fmt.Errorf("contrato criado, mas a franquia de correções falhou: %w", err)
	}
	detail := fmt.Sprintf("contrato da proposta %s: %s, %s por mês, de %s a %s",
		proposal.NumberLabel(p.Number), contractBasis(c), brl(c.MonthlyCents), c.StartsOn, c.EndsOn)
	if err := s.record(ctx, operator.ActionContractCreate, sc.ID, c.ID, detail); err != nil {
		return nil, err
	}
	if err := s.applyContract(ctx, sc.ID, c); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, sc.ID)
}

// UpdateContract grava uma versão nova do contrato vigente (CT-05). base é a
// versão lida pelo operador: 409 se outra pessoa salvou antes. from (AAAA-MM,
// vazio = mês seguinte) é o mês a partir do qual o valor novo vale nas
// mensalidades sem pagamento nem ajuste (SPEC-026 ED-01..ED-04). Com
// preview, devolve só o plano, sem gravar (ED-03).
func (s *Service) UpdateContract(ctx context.Context, schoolID string, base int, e contract.Edit, from string, preview bool) (*ContractView, *contract.EditPlan, error) {
	if err := s.contractStore(); err != nil {
		return nil, nil, err
	}
	cur, err := s.contracts.CurrentContract(ctx, schoolID)
	if err != nil {
		return nil, nil, err
	}
	if cur.Version != base {
		return nil, nil, contract.VersionConflict()
	}
	next, err := cur.Apply(e)
	if err != nil {
		return nil, nil, err
	}
	if from, err = s.effectiveFrom(from); err != nil {
		return nil, nil, err
	}
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return nil, nil, err
	}
	now := s.clock.Now()
	plan := book.PlanEdit(next, from, s.today(), now)
	if preview {
		return nil, &plan, nil
	}
	if len(plan.Blocked) > 0 {
		return nil, nil, contract.BlockedCharges(periodsOf(plan.Blocked))
	}
	next.CreatedBy, next.CreatedAt = s.operatorName(ctx), now
	// O marco ocupa um número do livro antes de mexer nas mensalidades: um
	// pagamento lido antes desta edição falha em vez de usar valores velhos.
	if err := s.mark(ctx, book, schoolID, fmt.Sprintf("contrato v%d → v%d", cur.Version, next.Version)); err != nil {
		return nil, nil, err
	}
	if err := s.contracts.ReplaceContract(ctx, &next); err != nil {
		return nil, nil, err
	}
	changed := append(append(append([]contract.Charge{}, plan.Update...), plan.Cancel...), plan.Kept...)
	if err := s.contracts.UpdateCharges(ctx, changed); err != nil {
		return nil, nil, err
	}
	if err := s.contracts.EnsureCharges(ctx, plan.Added); err != nil {
		return nil, nil, err
	}
	detail := fmt.Sprintf("contrato v%d → v%d: %s", cur.Version, next.Version, contract.Diff(*cur, next))
	if len(plan.Update)+len(plan.Kept)+len(plan.Added)+len(plan.Cancel) > 0 {
		detail += fmt.Sprintf(" (a partir de %s: %d mensalidades recalculadas, %d mantidas por ter pagamento ou ajuste, %d novas, %d canceladas)",
			from, len(plan.Update), len(plan.Kept), len(plan.Added), len(plan.Cancel))
	}
	if err := s.record(ctx, operator.ActionContractUpdate, schoolID, next.ID, detail); err != nil {
		return nil, nil, err
	}
	if err := s.applyContract(ctx, schoolID, next); err != nil {
		return nil, nil, err
	}
	v, err := s.SchoolContract(ctx, schoolID)
	return v, nil, err
}

// effectiveFrom confere o "vale a partir de" (ED-01): AAAA-MM, do mês
// corrente em diante; vazio é o mês seguinte.
func (s *Service) effectiveFrom(from string) (string, error) {
	now := s.clock.Now().In(statementZone)
	if from == "" {
		return now.AddDate(0, 1, 1-now.Day()).Format("2006-01"), nil
	}
	if _, err := time.Parse("2006-01", from); err != nil || from < now.Format("2006-01") {
		return "", lessonplan.Invalid("mês de início do valor novo inválido",
			lessonplan.FieldError{Field: "effective_from", Reason: "invalid"})
	}
	return from, nil
}

func periodsOf(charges []contract.Charge) []string {
	out := make([]string, 0, len(charges))
	for _, ch := range charges {
		out = append(out, ch.Period)
	}
	return out
}

// mark grava um marco no livro da escola (EntryMark).
func (s *Service) mark(ctx context.Context, book contract.Book, schoolID, note string) error {
	return s.contracts.AppendEntry(ctx, &contract.Entry{
		ID: s.ids.NewID("led"), SchoolID: schoolID, Seq: book.Version + 1, Kind: contract.EntryMark, Note: note,
		CreatedBy: s.operatorName(ctx), CreatedAt: s.clock.Now(),
	})
}

// applyContract grava na escola o que vem do contrato (CT-03): professores
// ilimitados (DIDAX-COM-001), os módulos do nível e os termos 2.0 (plano e
// alunos licenciados). O Letramento ligado à parte continua ligado.
func (s *Service) applyContract(ctx context.Context, schoolID string, c contract.Contract) error {
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return err
	}
	if sc.TeacherLimit != 0 {
		before := sc.TeacherLimit
		sc.TeacherLimit = 0
		sc.UpdatedAt = s.clock.Now()
		if err := s.schools.UpdateSchool(ctx, sc); err != nil {
			return err
		}
		if err := s.record(ctx, operator.ActionContractApply, schoolID, c.ID,
			fmt.Sprintf("limite de professores %s → sem limite", limitLabel(before))); err != nil {
			return err
		}
	}
	if s.records != nil && c.Mode == proposal.ModePerStudent {
		t, err := s.SchoolTerms(ctx, schoolID)
		if err != nil {
			return err
		}
		if t.PlanID != c.PlanID || t.LicensedStudents != c.Students {
			if _, err := s.SetSchoolTerms(ctx, schoolID, TermsInput{PlanID: c.PlanID, LicensedStudents: c.Students,
				DiscountCents: t.DiscountCents, Conditions: t.Conditions}); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
				return fmt.Errorf("contrato aplicado, mas gravar os termos falhou: %w", err)
			}
		}
	}
	if err := s.ensureContractBudget(ctx, schoolID, c); err != nil {
		return fmt.Errorf("contrato aplicado, mas criar a franquia de IA falhou: %w", err)
	}
	if mods := contractModules(*sc, c); !sameModules(sc.EnabledModules(), mods) && s.modules != nil {
		if _, err := s.SetSchoolModules(ctx, schoolID, mods, sc.ModulesVersion); err != nil {
			return fmt.Errorf("contrato aplicado, mas trocar os módulos falhou: %w", err)
		}
	}
	return nil
}

// contractModules são os recursos do contrato (DIDAX-COM-004). Contrato sem
// nenhuma parte do Letramento (o caso antigo, em que ele era vendido à
// parte) mantém as partes que a escola já tem.
func contractModules(sc school.School, c contract.Contract) []school.Module {
	mods := c.Modules()
	for _, m := range mods {
		if m.Group() == school.GroupLetramento {
			return mods
		}
	}
	for _, m := range school.LetramentoModules() {
		if sc.Modules != nil && sc.HasModule(m) {
			mods = append(mods, m)
		}
	}
	norm, _ := school.NormalizeModules(mods)
	return norm
}

// contractBasis descreve a base da cobrança para a auditoria.
func contractBasis(c contract.Contract) string {
	if c.Mode == proposal.ModeFixed {
		return "valor fechado"
	}
	return fmt.Sprintf("%d alunos a %s", c.Students, brl(c.StudentPriceCents))
}

// SchoolContract devolve a aba Contrato: versão vigente, versões anteriores,
// mensalidades com saldo e o livro (SPEC-026), situação financeira (CT-06),
// vigência e divergências (CT-04).
func (s *Service) SchoolContract(ctx context.Context, schoolID string) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	today := s.today()
	out := &ContractView{SchoolID: sc.ID, Today: today, Finance: contract.FinanceNoContract}
	out.ActiveStudents = s.schoolLicensing(ctx, sc.ID, 0, 0).Registered
	if out.Versions, err = s.contracts.ContractVersions(ctx, sc.ID); err != nil {
		return nil, err
	}
	cur, err := s.contracts.CurrentContract(ctx, sc.ID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return out, s.fillLedger(ctx, out, nil)
	}
	if err != nil {
		return nil, err
	}
	out.Current = cur
	// Rede de segurança (MS-07): contrato gravado pela regra antiga ganha as
	// mensalidades que faltam; as que existem não mudam.
	if err := s.contracts.EnsureCharges(ctx, cur.Schedule(s.clock.Now())); err != nil {
		return nil, err
	}
	out.Expired, out.Expiring = cur.Expired(today), cur.Expiring(today)
	out.CanRenew = cur.CanRenew(today)
	out.Divergences = divergences(*sc, *cur, out.ActiveStudents)
	if out.AIReserve, err = s.SchoolAIReserve(ctx, cur); err != nil {
		return nil, err
	}
	return out, s.fillLedger(ctx, out, cur)
}

// fillLedger põe na aba as mensalidades de todos os contratos da escola (as
// de um contrato encerrado ou renovado continuam devidas), o livro, o
// resumo e a situação financeira.
func (s *Service) fillLedger(ctx context.Context, out *ContractView, cur *contract.Contract) error {
	book, err := s.loadBook(ctx, out.SchoolID)
	if err != nil {
		return err
	}
	out.LedgerVersion = book.Version
	out.Finance = book.Finance(cur != nil)
	out.Charges = make([]ChargeView, 0, len(book.States))
	for _, st := range book.States {
		v := ChargeView{ChargeState: st}
		if cur != nil && st.ContractID == cur.ID && st.PriceKept && !st.Cancelled() && st.AmountCents != cur.ChargeAmount() {
			v.PreviousPrice = true
		}
		out.Charges = append(out.Charges, v)
		if st.Cancelled() {
			continue
		}
		out.Summary.ContractedCents += st.AmountCents
		out.Summary.ReceivedCents += st.PaidCents
		switch st.Status {
		case contract.ChargeOverdue:
			out.Summary.OverdueCents += st.BalanceCents
		case contract.ChargeDue:
			out.Summary.ToReceiveCents += st.BalanceCents
		}
	}
	out.Entries = []EntryView{}
	for i := len(book.Entries) - 1; i >= 0; i-- {
		e := book.Entries[i]
		if e.Kind == contract.EntryPayment || e.Kind == contract.EntryAdjustment {
			out.Entries = append(out.Entries, EntryView{Entry: e, Reversed: book.Reversed(e.ID)})
		}
	}
	return nil
}

// loadBook lê as mensalidades e o livro da escola.
func (s *Service) loadBook(ctx context.Context, schoolID string) (contract.Book, error) {
	charges, err := s.contracts.ListCharges(ctx, schoolID)
	if err != nil {
		return contract.Book{}, err
	}
	entries, err := s.contracts.ListEntries(ctx, schoolID)
	if err != nil {
		return contract.Book{}, err
	}
	return contract.NewBook(charges, entries, s.today()), nil
}

// divergences: alunos ativos acima do contratado (a cobrança é por aluno
// ativo, DIDAX-COM-001 §5), limite de professores e módulos diferentes.
func divergences(sc school.School, c contract.Contract, activeStudents int) []Divergence {
	out := []Divergence{}
	if c.Mode == proposal.ModePerStudent && activeStudents > c.Students {
		out = append(out, Divergence{Field: "alunos", Contract: fmt.Sprint(c.Students), School: fmt.Sprint(activeStudents)})
	}
	if sc.TeacherLimit != 0 {
		out = append(out, Divergence{Field: "limite_professores", Contract: "sem limite", School: limitLabel(sc.TeacherLimit)})
	}
	if mods := contractModules(sc, c); !sameModules(sc.EnabledModules(), mods) {
		out = append(out, Divergence{Field: "modulos", Contract: joinModules(mods), School: joinModules(sc.EnabledModules())})
	}
	return out
}

// PaymentRequest é o pagamento digitado, com o número do livro lido.
type PaymentRequest struct {
	contract.PaymentInput
	LedgerVersion int
}

// AllocationView é uma linha da prévia do pagamento (PG-05).
type AllocationView struct {
	ChargeID     string
	Period       string
	Cents        int64
	BalanceAfter int64
}

// PreviewPayment mostra como o valor se distribui, sem gravar (PG-05).
func (s *Service) PreviewPayment(ctx context.Context, schoolID string, in contract.PaymentInput) ([]AllocationView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	alloc, err := book.Allocate(normalizePayment(in))
	if err != nil {
		return nil, err
	}
	out := make([]AllocationView, 0, len(alloc))
	for _, a := range alloc {
		st, _ := book.State(a.ChargeID)
		out = append(out, AllocationView{ChargeID: a.ChargeID, Period: st.Period, Cents: a.Cents, BalanceAfter: st.BalanceCents - a.Cents})
	}
	return out, nil
}

func normalizePayment(in contract.PaymentInput) contract.PaymentInput {
	in.PaidOn, in.Note = strings.TrimSpace(in.PaidOn), strings.TrimSpace(in.Note)
	return in
}

// checkLedger confere o número do livro lido pelo operador (409 se outra
// pessoa lançou antes).
func checkLedger(book contract.Book, read int) error {
	if book.Version != read {
		return contract.VersionConflict()
	}
	return nil
}

// RegisterPayment grava um pagamento que quita uma ou várias mensalidades
// (PG-01..PG-04, PG-07).
func (s *Service) RegisterPayment(ctx context.Context, schoolID string, in PaymentRequest) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if err := checkLedger(book, in.LedgerVersion); err != nil {
		return nil, err
	}
	p := normalizePayment(in.PaymentInput)
	alloc, err := book.Allocate(p)
	if err != nil {
		return nil, err
	}
	e := contract.Entry{ID: s.ids.NewID("pay"), SchoolID: schoolID, Seq: book.Version + 1, Kind: contract.EntryPayment,
		On: p.PaidOn, AmountCents: p.AmountCents, Note: p.Note, Allocations: alloc,
		CreatedBy: s.operatorName(ctx), CreatedAt: s.clock.Now()}
	if err := s.contracts.AppendEntry(ctx, &e); err != nil {
		return nil, err
	}
	months := make([]string, 0, len(alloc))
	for _, a := range alloc {
		st, _ := book.State(a.ChargeID)
		months = append(months, fmt.Sprintf("%s %s", st.Period, brl(a.Cents)))
	}
	detail := fmt.Sprintf("pagamento de %s em %s: %s", brl(p.AmountCents), p.PaidOn, strings.Join(months, ", "))
	if p.Note != "" {
		detail += " (" + p.Note + ")"
	}
	if err := s.record(ctx, operator.ActionPayment, schoolID, e.ID, detail); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// AddAdjustment grava um desconto ou isenção numa mensalidade (AJ-01, AJ-02, AJ-04).
func (s *Service) AddAdjustment(ctx context.Context, schoolID, chargeID string, amount int64, reason string, ledgerVersion int) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if err := checkLedger(book, ledgerVersion); err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	if err := book.CheckAdjustment(chargeID, amount, reason); err != nil {
		return nil, err
	}
	e := contract.Entry{ID: s.ids.NewID("adj"), SchoolID: schoolID, Seq: book.Version + 1, Kind: contract.EntryAdjustment,
		AmountCents: amount, Note: reason, ChargeID: chargeID, CreatedBy: s.operatorName(ctx), CreatedAt: s.clock.Now()}
	if err := s.contracts.AppendEntry(ctx, &e); err != nil {
		return nil, err
	}
	st, _ := book.State(chargeID)
	if err := s.record(ctx, operator.ActionAdjustment, schoolID, e.ID,
		fmt.Sprintf("ajuste de %s na mensalidade %s: %s", brl(amount), st.Period, reason)); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// ReverseEntry estorna um pagamento (kind EntryPayment) ou um ajuste
// (EntryAdjustment) inteiro (PG-06, AJ-03).
func (s *Service) ReverseEntry(ctx context.Context, schoolID, kind, id string, ledgerVersion int) (*ContractView, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if err := checkLedger(book, ledgerVersion); err != nil {
		return nil, err
	}
	target, err := book.CheckReversal(kind, id)
	if err != nil {
		return nil, err
	}
	e := contract.Entry{ID: s.ids.NewID("rev"), SchoolID: schoolID, Seq: book.Version + 1, Kind: contract.EntryReversal,
		TargetID: id, CreatedBy: s.operatorName(ctx), CreatedAt: s.clock.Now()}
	if err := s.contracts.AppendEntry(ctx, &e); err != nil {
		return nil, err
	}
	action, what := operator.ActionPaymentReverse, "pagamento"
	if kind == contract.EntryAdjustment {
		action, what = operator.ActionAdjustReverse, "ajuste"
	}
	if err := s.record(ctx, action, schoolID, id, fmt.Sprintf("estorno do %s de %s", what, brl(target.AmountCents))); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// EndContract encerra o contrato vigente antes do fim (EN-01..EN-05). base
// é a versão lida.
func (s *Service) EndContract(ctx context.Context, schoolID string, base int, in contract.EndInput) (*ContractView, error) {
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
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	in.EndedOn, in.Reason = strings.TrimSpace(in.EndedOn), strings.TrimSpace(in.Reason)
	cancel, err := book.PlanEnd(*cur, in)
	if err != nil {
		return nil, err
	}
	if err := s.mark(ctx, book, schoolID, "encerramento do contrato"); err != nil {
		return nil, err
	}
	ended := *cur
	ended.Status, ended.EndedOn, ended.EndReason = contract.StatusEnded, in.EndedOn, in.Reason
	if err := s.contracts.SetContractStatus(ctx, &ended, contract.StatusCurrent); err != nil {
		return nil, err
	}
	if err := s.contracts.UpdateCharges(ctx, cancel); err != nil {
		return nil, err
	}
	if s.packs != nil && len(cur.Corrections) > 0 {
		// Os meses depois do encerramento não valem; o que já foi liberado
		// vale até o fim do dia do encerramento.
		if end, err := time.ParseInLocation(time.DateOnly, in.EndedOn, statementZone); err == nil {
			if _, err := s.packs.CutContract(ctx, schoolID, cur.ID, end.AddDate(0, 0, 1)); err != nil {
				return nil, fmt.Errorf("contrato encerrado, mas cortar a franquia de correções falhou: %w", err)
			}
		}
	}
	if err := s.record(ctx, operator.ActionContractEnd, schoolID, cur.ID,
		fmt.Sprintf("contrato encerrado em %s (%s): %d mensalidades canceladas", in.EndedOn, in.Reason, len(cancel))); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// RenewContract cria o contrato que sucede o vigente, vencido ou vencendo
// em até 30 dias (RV-01..RV-05). Os números da escola mudam já, pela regra
// de CP-02 (SD-05).
func (s *Service) RenewContract(ctx context.Context, schoolID string, base int, in contract.RenewInput) (*ContractView, error) {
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
	if !cur.CanRenew(s.today()) {
		return nil, lessonplan.Conflict("só o contrato vencido ou que vence em até 30 dias pode ser renovado")
	}
	n, err := cur.Renew(in)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	n.ID, n.CreatedBy, n.CreatedAt = s.ids.NewID("ctr"), s.operatorName(ctx), now
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if err := s.mark(ctx, book, schoolID, "renovação do contrato"); err != nil {
		return nil, err
	}
	old := *cur
	old.Status = contract.StatusRenewed
	if err := s.contracts.SetContractStatus(ctx, &old, contract.StatusCurrent); err != nil {
		return nil, err
	}
	if err := s.contracts.InsertContract(ctx, &n); err != nil {
		back := *cur
		_ = s.contracts.SetContractStatus(ctx, &back, contract.StatusRenewed)
		return nil, err
	}
	if err := s.contracts.EnsureCharges(ctx, n.Schedule(now)); err != nil {
		return nil, err
	}
	if err := s.grantContractCorrections(ctx, n); err != nil {
		return nil, fmt.Errorf("contrato renovado, mas a franquia de correções falhou: %w", err)
	}
	if err := s.record(ctx, operator.ActionContractRenew, schoolID, n.ID,
		fmt.Sprintf("contrato renovado: %s, %s por mês, de %s a %s (anterior %s)",
			contractBasis(n), brl(n.MonthlyCents), n.StartsOn, n.EndsOn, cur.ID)); err != nil {
		return nil, err
	}
	if err := s.applyContract(ctx, schoolID, n); err != nil {
		return nil, err
	}
	return s.SchoolContract(ctx, schoolID)
}

// OverdueNotice diz se a direção da escola deve ver o aviso de atraso hoje
// e desde quando há mensalidade vencida (AV-01, AV-04, AV-08). Não expõe
// valores: só o ID e o vencimento da vencida mais antiga.
func (s *Service) OverdueNotice(ctx context.Context, schoolID string) (chargeID, dueOn string, ok bool, err error) {
	if s.contracts == nil {
		return "", "", false, nil
	}
	book, err := s.loadBook(ctx, schoolID)
	if err != nil {
		return "", "", false, err
	}
	st, ok := book.NoticeDue()
	if !ok {
		return "", "", false, nil
	}
	return st.ID, st.DueOn, true, nil
}

// SchoolBilling resume o contrato de uma escola para a lista e o painel.
type SchoolBilling struct {
	Finance  string
	Expired  bool
	Expiring bool
	EndsOn   string
	// MonthlyCents é o valor mensal do contrato vigente; 0 sem contrato.
	MonthlyCents int64
	// DueThisMonth: devido nas mensalidades do mês (valor menos ajustes).
	DueThisMonth int64
	// PaidThisMonth: pagamentos com data no mês corrente.
	PaidThisMonth int64
	// OverdueCents: saldo das vencidas, de qualquer mês.
	OverdueCents int64
	// ForecastCents: saldo das mensalidades dos 3 meses seguintes (TL-07).
	ForecastCents int64
}

// billingBySchool resume as mensalidades por escola: as com contrato
// vigente e as que ainda devem algo de um contrato encerrado ou renovado.
func (s *Service) billingBySchool(ctx context.Context) (map[string]SchoolBilling, error) {
	out := map[string]SchoolBilling{}
	if s.contracts == nil {
		return out, nil
	}
	list, err := s.contracts.CurrentContracts(ctx)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	current := map[string]contract.Contract{}
	for _, c := range list {
		if err := s.contracts.EnsureCharges(ctx, c.Schedule(now)); err != nil { // MS-07
			return nil, err
		}
		current[c.SchoolID] = c
	}
	books, err := s.books(ctx)
	if err != nil {
		return nil, err
	}
	today := s.today()
	month := today[:7]
	local := now.In(statementZone)
	horizon := local.AddDate(0, 3, 1-local.Day()).Format("2006-01")
	for schoolID, book := range books {
		c, has := current[schoolID]
		b := SchoolBilling{Finance: book.Finance(has)}
		if !has && b.Finance != contract.FinanceOverdue {
			continue
		}
		if has {
			b.Expired, b.Expiring, b.EndsOn = c.Expired(today), c.Expiring(today), c.EndsOn
			b.MonthlyCents = c.MonthlyCents
		}
		for _, st := range book.States {
			if st.Cancelled() {
				continue
			}
			if st.Period == month {
				b.DueThisMonth += st.AmountCents - st.AdjustedCents
			}
			if st.Status == contract.ChargeOverdue {
				b.OverdueCents += st.BalanceCents
			}
			if st.Period > month && st.Period <= horizon {
				b.ForecastCents += st.BalanceCents
			}
		}
		for _, e := range book.Entries {
			if e.Kind == contract.EntryPayment && book.Active(e) && strings.HasPrefix(e.On, month) {
				b.PaidThisMonth += e.AmountCents
			}
		}
		out[schoolID] = b
	}
	for schoolID, c := range current { // contrato sem nenhuma mensalidade ainda
		if _, ok := out[schoolID]; !ok {
			out[schoolID] = SchoolBilling{Finance: contract.FinanceOK, Expired: c.Expired(today), Expiring: c.Expiring(today),
				EndsOn: c.EndsOn, MonthlyCents: c.MonthlyCents}
		}
	}
	return out, nil
}

// books lê as mensalidades e os livros de todas as escolas.
func (s *Service) books(ctx context.Context) (map[string]contract.Book, error) {
	charges, err := s.contracts.ListCharges(ctx, "")
	if err != nil {
		return nil, err
	}
	entries, err := s.contracts.ListEntries(ctx, "")
	if err != nil {
		return nil, err
	}
	bySchool := map[string][]contract.Charge{}
	for _, ch := range charges {
		bySchool[ch.SchoolID] = append(bySchool[ch.SchoolID], ch)
	}
	entriesBy := map[string][]contract.Entry{}
	for _, e := range entries {
		entriesBy[e.SchoolID] = append(entriesBy[e.SchoolID], e)
	}
	today := s.today()
	out := make(map[string]contract.Book, len(bySchool))
	for id, list := range bySchool {
		out[id] = contract.NewBook(list, entriesBy[id], today)
	}
	return out, nil
}

// FinanceValues é a ordem das situações financeiras para os filtros.
var FinanceValues = []string{contract.FinanceOK, contract.FinanceOverdue, contract.FinanceNoContract}

// ValidFinance confere um filtro de situação financeira.
func ValidFinance(v string) bool { return slices.Contains(FinanceValues, v) }

// BillingCharge é uma mensalidade na visão de todas as escolas (TL-06).
type BillingCharge struct {
	ChargeView
	SchoolName    string
	LedgerVersion int
}

// Billing lista as mensalidades não canceladas de todas as escolas, por
// vencimento, com os totais (TL-06). Cada linha leva o número do livro da
// escola, para registrar o pagamento ali mesmo.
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
		totals.add(b)
	}
	books, err := s.books(ctx)
	if err != nil {
		return nil, totals, err
	}
	names := map[string]string{}
	out := []BillingCharge{}
	for schoolID, book := range books {
		name, ok := names[schoolID]
		if !ok {
			if sc, err := s.schools.FindSchool(ctx, schoolID); err == nil {
				name = sc.Name
			}
			names[schoolID] = name
		}
		for _, st := range book.States {
			if st.Cancelled() {
				continue
			}
			out = append(out, BillingCharge{ChargeView: ChargeView{ChargeState: st}, SchoolName: name, LedgerVersion: book.Version})
		}
	}
	slices.SortStableFunc(out, func(a, b BillingCharge) int {
		if a.DueOn != b.DueOn {
			return strings.Compare(a.DueOn, b.DueOn)
		}
		if a.SchoolName != b.SchoolName {
			return strings.Compare(a.SchoolName, b.SchoolName)
		}
		return strings.Compare(a.ID, b.ID)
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

// ApplyProposalToNewSchool é o "Gerar contrato" de uma proposta para cliente
// que ainda não está no Didax (lead): cadastra a escola com o cadastro
// completado pelo operador (a tela parte dos dados da proposta), no nível
// dela, e aplica a proposta. id vazio é gerado do nome. Confere a proposta e
// o contrato antes de cadastrar, para um erro não deixar escola sem contrato.
func (s *Service) ApplyProposalToNewSchool(ctx context.Context, proposalID string, base int, id string, profile school.Profile, startsOn string, billingDay int) (*ContractView, error) {
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	p, err := s.proposals.GetProposal(ctx, proposalID)
	if err != nil {
		return nil, err
	}
	if p.Version != base {
		return nil, proposal.VersionConflict("a proposta")
	}
	if p.Status != proposal.StatusAccepted {
		return nil, lessonplan.Conflict("só a proposta aceita pode virar contrato")
	}
	if p.ContractID != "" {
		return nil, lessonplan.Conflict("esta proposta já foi aplicada a uma escola")
	}
	if p.Customer.SchoolID != "" {
		return nil, lessonplan.Conflict("a proposta já é de uma escola cadastrada: gere o contrato para ela")
	}
	if _, err := contract.FromProposal(*p, "sch_validacao", startsOn, billingDay, s.today()); err != nil {
		return nil, err
	}
	if strings.TrimSpace(profile.Name) == "" {
		profile.Name = p.Customer.Name
	}
	if strings.TrimSpace(id) == "" {
		if id, err = s.freeSchoolID(ctx, profile.Name); err != nil {
			return nil, err
		}
	}
	sc, err := s.CreateSchoolInOrganization(ctx, "", id, profile, p.Terms.ModulesOf())
	if err != nil {
		return nil, err
	}
	return s.ApplyProposal(ctx, proposalID, base, sc.ID, startsOn, billingDay)
}

// freeSchoolID monta um ID livre a partir do nome: sch_colegio-exemplo,
// sch_colegio-exemplo-2...
func (s *Service) freeSchoolID(ctx context.Context, name string) (string, error) {
	slug := slugPart(name, "-")
	if slug == "" {
		slug = "escola"
	}
	if len(slug) > 38 {
		slug = strings.Trim(slug[:38], "-")
	}
	for i := 1; i <= 50; i++ {
		id := "sch_" + slug
		if i > 1 {
			id = fmt.Sprintf("sch_%s-%d", slug, i)
		}
		if _, err := s.schools.FindSchool(ctx, id); lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return id, nil
		} else if err != nil {
			return "", err
		}
	}
	return "", lessonplan.Conflict("não foi possível gerar um código para a escola: cadastre-a antes")
}

// grantContractCorrections lança na escola a franquia mensal de correções
// de cada plano por correção do contrato (2026-12-23): um pacote por mês da
// vigência, que vale do início do mês até o fim do contrato, para o que
// sobra acumular. Contrato sem franquia não faz nada.
func (s *Service) grantContractCorrections(ctx context.Context, c contract.Contract) error {
	if s.packs == nil || len(c.Corrections) == 0 {
		return nil
	}
	months := c.CorrectionMonths(statementZone)
	end, err := time.ParseInLocation(time.DateOnly, c.EndsOn, statementZone)
	if err != nil || len(months) == 0 {
		return lessonplan.Invalid("vigência do contrato inválida para a franquia de correções")
	}
	until := end.AddDate(0, 0, 1)
	for _, q := range c.Corrections {
		n, err := s.packs.GrantContract(ctx, c.SchoolID, c.ID, q.PlanName, q.Monthly, q.PriceCents, q.Scope, months, until, s.operatorName(ctx))
		if err != nil {
			return err
		}
		if err := s.record(ctx, operator.ActionLiteracyPackGrant, c.SchoolID, c.ID,
			fmt.Sprintf("franquia %s: %d correções por mês em %d pacotes mensais, acumulando até %s", q.PlanName, q.Monthly, n, end.Format("02/01/2006"))); err != nil {
			return err
		}
	}
	return nil
}
