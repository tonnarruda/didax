// Package contract é o contrato de uma escola com o Didax (SPEC-024): o que
// foi vendido (nível, alunos, preço por aluno e mínimo, ou valor fechado;
// implantação e condição de piloto, DIDAX-COM-001) e as mensalidades da
// vigência, com os pagamentos e ajustes que a operação registra (SPEC-026).
//
// O contrato nasce de uma proposta comercial aceita (CT-02) e liga os
// módulos do nível na escola; professores são ilimitados (CT-03). A cobrança é
// emitida fora do sistema; aqui ela só é registrada (BL-07).
package contract

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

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
	Mode        string // proposal.ModePerStudent | proposal.ModeFixed
	Package     string
	PlanID      string
	PlanVersion int
	// PlanName e PlanModules: o nome e os recursos do plano, congelados no
	// contrato (DIDAX-COM-004 R-03). Contrato antigo não tem: vale o nível.
	PlanName          string
	PlanModules       []school.Module
	Students          int
	StudentPriceCents int64
	MinimumCents      int64
	// AddonFixedCents: planos de valor fixo somados ao mensal por aluno
	// (proposta com vários planos, 2026-12-23).
	AddonFixedCents int64
	// Corrections: franquias mensais de correção do Letramento, uma por
	// plano por correção (2026-12-23). Viram um pacote por mês na escola,
	// válido até o fim do contrato: o que sobra acumula.
	Corrections []CorrectionQuota
	// MonthlyCents é o valor mensal (no anual, o equivalente).
	MonthlyCents int64
	// AnnualCents é o valor cobrado por ano (à vista ou valor fechado anual); 0 nas demais formas.
	AnnualCents int64
	// UpfrontDiscountPct: desconto à vista já aplicado em AnnualCents.
	UpfrontDiscountPct int
	// SetupFeeCents é a implantação, somada à primeira mensalidade (0 no piloto).
	SetupFeeCents int64
	// PilotMonths e PilotDiscountPct: as primeiras mensalidades com desconto de piloto.
	PilotMonths      int
	PilotDiscountPct int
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
		Mode: t.Mode, Package: t.Package, PlanID: t.PlanID, PlanVersion: t.PlanVersion,
		PlanName: t.PlanName, PlanModules: append([]school.Module(nil), t.Modules...),
		Students: t.Students, StudentPriceCents: t.StudentPriceCents, MinimumCents: t.MinimumCents, AddonFixedCents: t.AddonFixedCents,
		Corrections:  quotasOf(t.Plans),
		MonthlyCents: tot.MonthlyCents, AnnualCents: tot.AnnualCents, UpfrontDiscountPct: t.UpfrontDiscountPct,
		SetupFeeCents: tot.SetupFeeCents, PilotMonths: tot.PilotMonths, PilotDiscountPct: t.PilotDiscountPct,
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
	if c.Mode != proposal.ModePerStudent && c.Mode != proposal.ModeFixed {
		add("mode", "invalid")
	}
	if len(c.PlanModules) > 0 {
		if err := school.ValidateSelection(c.PlanModules, "modules"); err != nil {
			add("modules", "invalid")
		}
	} else if _, ok := school.PackageModules(c.Package); !ok {
		add("package", "invalid")
	}
	if c.Mode == proposal.ModePerStudent && (c.Students < 1 || c.Students > proposal.MaxStudents) {
		add("students", "out_of_range")
	}
	if c.SetupFeeCents < 0 || c.SetupFeeCents > proposal.MaxPriceCents {
		add("setup_fee", "out_of_range")
	}
	if c.PilotMonths < 0 || c.PilotDiscountPct < 0 || c.PilotDiscountPct > 100 {
		add("pilot", "out_of_range")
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

// Modules são os recursos que o contrato liga na escola (CT-03): os
// congelados do plano ou, no contrato antigo, os do nível (sem Letramento,
// que era vendido à parte).
func (c Contract) Modules() []school.Module {
	return school.ModulesOf(c.PlanModules, c.Package, nil)
}

// LevelLabel é o nome do que a escola contratou.
func (c Contract) LevelLabel() string {
	if c.PlanName != "" {
		return c.PlanName
	}
	return c.Package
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
	Students     *int
	MonthlyCents *int64
	EndsOn       *string
	BillingDay   *int
	Notes        *string
}

// CorrectionQuota é a franquia mensal de correções de um plano.
type CorrectionQuota struct {
	PlanName   string
	Monthly    int
	PriceCents int64
	Scope      []school.Module
}

// PerStudentMonthly é o mensal por aluno: alunos × preço, nunca abaixo do
// mínimo, mais os planos de valor fixo.
func (c Contract) PerStudentMonthly(students int) int64 {
	return max(int64(students)*c.StudentPriceCents, c.MinimumCents) + c.AddonFixedCents
}

// Apply devolve a próxima versão com as mudanças. No contrato por aluno,
// mudar os alunos recalcula o mensal pelo preço e mínimo da versão anterior
// (a não ser que o mensal venha explícito); no anual à vista, o anual também.
func (c Contract) Apply(e Edit) (Contract, error) {
	n := c
	n.Version = c.Version + 1
	n.Status = StatusCurrent
	monthly := e.MonthlyCents
	if e.Students != nil {
		n.Students = *e.Students
		if c.Mode == proposal.ModePerStudent && monthly == nil && c.StudentPriceCents > 0 {
			v := c.PerStudentMonthly(n.Students)
			monthly = &v
		}
	}
	if monthly != nil {
		n.MonthlyCents = *monthly
		if n.Annual() {
			if c.Mode == proposal.ModePerStudent {
				year := *monthly * 12
				n.AnnualCents = year - (year*int64(c.UpfrontDiscountPct)+50)/100
			} else {
				n.AnnualCents = *monthly * 12
			}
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
	if a.Students != b.Students {
		out = append(out, fmt.Sprintf("alunos %d → %d", a.Students, b.Students))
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

// quotasOf tira dos planos da proposta as franquias de correção.
func quotasOf(plans []proposal.PlanRef) []CorrectionQuota {
	var out []CorrectionQuota
	for _, p := range plans {
		if p.Corrections > 0 {
			out = append(out, CorrectionQuota{PlanName: p.Name, Monthly: p.Corrections, PriceCents: p.CorrectionPriceCents,
				Scope: append([]school.Module(nil), p.Scope...)})
		}
	}
	return out
}

// CorrectionMonths são o início de cada mês da vigência (de StartsOn, de mês
// em mês, até EndsOn), no fuso dado: quando cada pacote mensal começa a
// valer.
func (c Contract) CorrectionMonths(loc *time.Location) []time.Time {
	start, err1 := time.ParseInLocation(time.DateOnly, c.StartsOn, loc)
	end, err2 := time.ParseInLocation(time.DateOnly, c.EndsOn, loc)
	if err1 != nil || err2 != nil {
		return nil
	}
	var out []time.Time
	for m := start; !m.After(end); m = start.AddDate(0, len(out), 0) {
		out = append(out, m)
		if len(out) > 120 {
			break
		}
	}
	return out
}
