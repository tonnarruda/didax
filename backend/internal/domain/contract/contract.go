// Package contract é o contrato de uma escola com o Didax (SPEC-024): o que
// foi vendido (vagas de professor, créditos de IA por professor, módulos e
// valor) e as mensalidades da vigência, com os pagamentos e ajustes que a
// operação registra (SPEC-026).
//
// O contrato nasce de uma proposta comercial aceita (CT-02) e manda nos
// números da escola: vagas, franquia de IA e módulos (CT-03). A cobrança é
// emitida fora do sistema; aqui ela só é registrada (BL-07).
package contract

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Situação de uma versão do contrato.
const (
	StatusCurrent  = "vigente"
	StatusReplaced = "substituido"
	// StatusEnded: encerrado antes do fim (SPEC-026 EN-04).
	StatusEnded = "encerrado"
	// StatusRenewed: deu lugar a um contrato novo (SPEC-026 RV-03).
	StatusRenewed = "renovado"
)

// Situação financeira da escola (CT-06), calculada pelas cobranças.
const (
	FinanceOK         = "em_dia"
	FinanceOverdue    = "em_atraso"
	FinanceNoContract = "sem_contrato"
)

// Limites.
const (
	DefaultBillingDay = 10
	MaxBillingDay     = 28
	MaxNotes          = 2_000
	// MaxMovementNote: observação do pagamento e motivo do ajuste ou do
	// encerramento (SPEC-026 PG-01, AJ-01, EN-01).
	MaxMovementNote = 200
	// ExpiringDays: contrato que vence em até este número de dias aparece
	// no painel (CT-07).
	ExpiringDays = 30
	// maxCharges limita as mensalidades de um contrato (60 meses).
	maxCharges = proposal.MaxMonths
)

// Contract é uma versão do contrato de uma escola.
type Contract struct {
	ID         string
	SchoolID   string
	ProposalID string
	// Version começa em 1 e sobe a cada edição (CT-05).
	Version int
	Status  string
	// Termos copiados da proposta (CT-01).
	Mode               string // proposal.ModePerTeacher | proposal.ModeFixed
	Package            string
	Fluency            bool
	LetramentoTeachers int
	Teachers           int
	CreditsPerTeacher  int
	// MonthlyCents é o valor mensal (no valor fechado anual, o equivalente).
	MonthlyCents int64
	// AnnualCents é o valor fechado anual; 0 nas demais formas.
	AnnualCents    int64
	BRLPerUSDCents int64
	// StartsOn e EndsOn são AAAA-MM-DD; EndsOn é o último dia de vigência.
	StartsOn   string
	EndsOn     string
	BillingDay int
	Notes      string
	// EndedOn e EndReason: encerramento antes do fim (EN-04).
	EndedOn   string
	EndReason string
	// RenewedFrom: contrato que este renovou (RV-03).
	RenewedFrom string
	CreatedBy   string
	CreatedAt   time.Time
}

// FromProposal monta a primeira versão do contrato a partir da proposta
// aceita (CT-02). startsOn vazio começa hoje; a vigência dura os meses da
// proposta.
func FromProposal(p proposal.Proposal, schoolID, startsOn string, billingDay int, today string) (Contract, error) {
	if startsOn == "" {
		startsOn = today
	}
	start, err := time.Parse(time.DateOnly, startsOn)
	if err != nil {
		return Contract{}, lessonplan.Invalid("data de início inválida",
			lessonplan.FieldError{Field: "starts_on", Reason: "invalid"})
	}
	t := p.Terms
	tot := t.Compute()
	c := Contract{
		SchoolID: schoolID, ProposalID: p.ID, Version: 1, Status: StatusCurrent,
		Mode: t.Mode, Package: t.Package, Fluency: t.Fluency, LetramentoTeachers: t.LetramentoTeachersOrAll(),
		Teachers: t.Teachers, CreditsPerTeacher: t.CreditsPerTeacher,
		MonthlyCents: tot.MonthlyCents, AnnualCents: tot.AnnualCents, BRLPerUSDCents: t.BRLPerUSDCents,
		StartsOn: startsOn, EndsOn: start.AddDate(0, t.Months, -1).Format(time.DateOnly),
		BillingDay: billingDay, Notes: t.Notes,
	}
	if c.BillingDay == 0 {
		c.BillingDay = DefaultBillingDay
	}
	return c, c.Validate()
}

// Validate confere a versão antes de gravar.
func (c Contract) Validate() error {
	var fe []lessonplan.FieldError
	add := func(field, reason string) { fe = append(fe, lessonplan.FieldError{Field: field, Reason: reason}) }
	if c.SchoolID == "" {
		add("school_id", "required")
	}
	if c.Mode != proposal.ModePerTeacher && c.Mode != proposal.ModeFixed {
		add("mode", "invalid")
	}
	if _, ok := school.PackageModules(c.Package); !ok {
		add("package", "invalid")
	}
	if c.Teachers < 1 || c.Teachers > proposal.MaxTeachers {
		add("teachers", "out_of_range")
	}
	if c.Fluency && (c.LetramentoTeachers < 1 || c.LetramentoTeachers > c.Teachers) {
		add("letramento_teachers", "out_of_range")
	}
	if c.CreditsPerTeacher < 0 || c.CreditsPerTeacher > proposal.MaxCredits {
		add("credits_per_teacher", "out_of_range")
	}
	if c.Franchise() > school.MaxCreditsMonthly {
		add("credits_per_teacher", "out_of_range")
	}
	if c.MonthlyCents < 0 || c.MonthlyCents > proposal.MaxFixedCents || c.AnnualCents < 0 || c.AnnualCents > proposal.MaxFixedCents {
		add("monthly_cents", "out_of_range")
	}
	start, errS := time.Parse(time.DateOnly, c.StartsOn)
	if errS != nil {
		add("starts_on", "invalid")
	}
	end, errE := time.Parse(time.DateOnly, c.EndsOn)
	if errE != nil {
		add("ends_on", "invalid")
	}
	if errS == nil && errE == nil && end.Before(start) {
		add("ends_on", "before_start")
	}
	if c.BillingDay < 1 || c.BillingDay > MaxBillingDay {
		add("billing_day", "out_of_range")
	}
	if utf8.RuneCountInString(c.Notes) > MaxNotes {
		add("notes", "too_long")
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os campos do contrato", fe...)
	}
	return nil
}

// Franchise é a franquia mensal de IA do contrato: créditos por professor
// vezes as vagas (CP-01).
func (c Contract) Franchise() int { return c.Teachers * c.CreditsPerTeacher }

// Months é a duração da vigência em meses: do início até o dia seguinte ao
// fim (15/12 a 14/12 do ano seguinte = 12). Zero com datas inválidas.
func (c Contract) Months() int {
	start, err1 := time.Parse(time.DateOnly, c.StartsOn)
	end, err2 := time.Parse(time.DateOnly, c.EndsOn)
	if err1 != nil || err2 != nil || end.Before(start) {
		return 0
	}
	after := end.AddDate(0, 0, 1)
	m := (after.Year()-start.Year())*12 + int(after.Month()) - int(start.Month())
	if after.Day() < start.Day() {
		m--
	}
	if m < 1 {
		m = 1
	}
	return m
}

// AIReferenceMicroUSD é o custo de IA de referência do contrato, em
// micro-dólares: a franquia mensal vezes o custo de referência de 1 crédito
// (credits.MicroUSDPerCredit), por mês e na vigência inteira. É o teto que a
// franquia pode consumir na Anthropic, não o gasto medido.
func (c Contract) AIReferenceMicroUSD() (monthly, total int64) {
	monthly = int64(c.Franchise()) * credits.MicroUSDPerCredit
	return monthly, monthly * int64(c.Months())
}

// Modules são os módulos que o contrato liga na escola (CT-03).
func (c Contract) Modules() []school.Module {
	mods, _ := school.PackageModules(c.Package)
	if c.Fluency {
		mods = school.WithFluency(mods)
	}
	return mods
}

// Annual: uma mensalidade a cada 12 meses (valor fechado por ano, MS-04).
func (c Contract) Annual() bool { return c.AnnualCents > 0 }

// Expired: a vigência terminou antes de hoje (CT-07).
func (c Contract) Expired(today string) bool { return c.EndsOn < today }

// Expiring: vence em até ExpiringDays dias, contando hoje (CT-07).
func (c Contract) Expiring(today string) bool {
	if c.Expired(today) {
		return false
	}
	t, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return false
	}
	return c.EndsOn <= t.AddDate(0, 0, ExpiringDays).Format(time.DateOnly)
}

// Edit é o que o operador muda numa versão nova (CT-05). Campos nil ficam.
type Edit struct {
	Teachers          *int
	CreditsPerTeacher *int
	MonthlyCents      *int64
	EndsOn            *string
	BillingDay        *int
	Notes             *string
}

// Apply devolve a próxima versão com as mudanças. O valor por professor
// acompanha as vagas: no contrato por professor, mudar as vagas recalcula o
// mensal pelo valor unitário da versão anterior (a não ser que o mensal venha
// explícito).
func (c Contract) Apply(e Edit) (Contract, error) {
	n := c
	n.Version = c.Version + 1
	n.Status = StatusCurrent
	if e.Teachers != nil {
		if c.Mode == proposal.ModePerTeacher && c.Teachers > 0 && e.MonthlyCents == nil {
			n.MonthlyCents = c.MonthlyCents * int64(*e.Teachers) / int64(c.Teachers)
		}
		n.Teachers = *e.Teachers
		if n.Fluency && n.LetramentoTeachers > n.Teachers {
			n.LetramentoTeachers = n.Teachers
		}
	}
	if e.CreditsPerTeacher != nil {
		n.CreditsPerTeacher = *e.CreditsPerTeacher
	}
	if e.MonthlyCents != nil {
		n.MonthlyCents = *e.MonthlyCents
		if n.Annual() {
			n.AnnualCents = *e.MonthlyCents * 12
		}
	}
	if e.EndsOn != nil {
		n.EndsOn = strings.TrimSpace(*e.EndsOn)
	}
	if e.BillingDay != nil {
		n.BillingDay = *e.BillingDay
	}
	if e.Notes != nil {
		n.Notes = strings.TrimSpace(*e.Notes)
	}
	return n, n.Validate()
}

// Diff descreve o que mudou entre duas versões, para a auditoria.
func Diff(a, b Contract) string {
	var out []string
	if a.Teachers != b.Teachers {
		out = append(out, fmt.Sprintf("vagas %d → %d", a.Teachers, b.Teachers))
	}
	if a.CreditsPerTeacher != b.CreditsPerTeacher {
		out = append(out, fmt.Sprintf("créditos por professor %d → %d", a.CreditsPerTeacher, b.CreditsPerTeacher))
	}
	if a.MonthlyCents != b.MonthlyCents {
		out = append(out, fmt.Sprintf("mensal %d → %d centavos", a.MonthlyCents, b.MonthlyCents))
	}
	if a.EndsOn != b.EndsOn {
		out = append(out, fmt.Sprintf("fim %s → %s", a.EndsOn, b.EndsOn))
	}
	if a.BillingDay != b.BillingDay {
		out = append(out, fmt.Sprintf("vencimento dia %d → %d", a.BillingDay, b.BillingDay))
	}
	if a.Notes != b.Notes {
		out = append(out, "observações")
	}
	if len(out) == 0 {
		return "sem alterações"
	}
	return strings.Join(out, "; ")
}

// VersionConflict: outra pessoa salvou o contrato antes (409).
func VersionConflict() *lessonplan.Error {
	return &lessonplan.Error{Code: lessonplan.CodeVersionConflict,
		Message: "o contrato foi alterado por outra pessoa: recarregue para ver a versão atual"}
}
