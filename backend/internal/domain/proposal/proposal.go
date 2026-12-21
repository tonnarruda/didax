// Package proposal é a proposta comercial que o backoffice monta para uma
// escola (DIDAX-COM-001): plano por aluno com mínimo mensal, ou valor
// fechado, mais a taxa de implantação.
//
// Valores em centavos de real. O preço por aluno e o mínimo vêm do plano
// comercial do nível; implantação, desconto à vista e condição de piloto vêm
// das condições comerciais. A proposta copia tudo a cada vez que o rascunho
// é salvo e congela quando é enviada, para o PDF entregue à escola não mudar.
// O Letramento não entra na proposta: é vendido em pacotes de correções.
package proposal

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Forma de cobrança.
const (
	// ModePerStudent: alunos × preço do plano, nunca abaixo do mínimo mensal.
	ModePerStudent = "por_aluno"
	// ModeFixed: valor fechado, digitado por mês ou por ano (ex.: rede pública).
	ModeFixed = "valor_fechado"
)

// Período do valor fechado.
const (
	PeriodMonth = "mes"
	PeriodYear  = "ano"
)

// Situação da proposta.
const (
	StatusDraft    = "rascunho"
	StatusSent     = "enviada"
	StatusAccepted = "aceita"
	StatusDeclined = "recusada"
)

// Limites de entrada.
const (
	MaxPriceCents   = 100_000_000    // R$ 1 milhão por aluno
	MaxFixedCents   = 10_000_000_000 // R$ 100 milhões no valor fechado (mês ou ano)
	MaxStudents     = 1_000_000
	MaxMonths       = 60
	MaxNotes        = 2_000
	MaxText         = 200
	DefaultMonths   = 12
	DefaultValidity = 5 // dias até a validade de uma proposta nova (SPEC-026 PR-01)
)

// Condições comerciais padrão (DIDAX-COM-001 §5).
const (
	DefaultSetupFeeCents      = 150_000 // R$ 1.500
	DefaultUpfrontDiscountPct = 8
	DefaultPilotMonths        = 3
	DefaultPilotDiscountPct   = 50
)

// PriceTable são as condições comerciais do Didax, iguais para todas as
// propostas. O preço por aluno e o mínimo ficam nos planos comerciais.
type PriceTable struct {
	// SetupFeeCents é a taxa de implantação, cobrada uma vez.
	SetupFeeCents int64
	// UpfrontDiscountPct é o desconto do pagamento anual à vista.
	UpfrontDiscountPct int
	// Escola-piloto: implantação isenta e os primeiros PilotMonths meses
	// com PilotDiscountPct de desconto.
	PilotMonths      int
	PilotDiscountPct int
	Version          int
	UpdatedAt        time.Time
}

// DefaultTable são as condições antes de alguém configurar.
func DefaultTable() PriceTable {
	return PriceTable{SetupFeeCents: DefaultSetupFeeCents, UpfrontDiscountPct: DefaultUpfrontDiscountPct,
		PilotMonths: DefaultPilotMonths, PilotDiscountPct: DefaultPilotDiscountPct}
}

// Validate confere as condições antes de gravar.
func (t PriceTable) Validate() error {
	var fe []lessonplan.FieldError
	if t.SetupFeeCents < 0 || t.SetupFeeCents > MaxPriceCents {
		fe = append(fe, lessonplan.FieldError{Field: "setup_fee", Reason: "out_of_range"})
	}
	if t.UpfrontDiscountPct < 0 || t.UpfrontDiscountPct > 50 {
		fe = append(fe, lessonplan.FieldError{Field: "upfront_discount_pct", Reason: "out_of_range"})
	}
	if t.PilotMonths < 0 || t.PilotMonths > 12 {
		fe = append(fe, lessonplan.FieldError{Field: "pilot_months", Reason: "out_of_range"})
	}
	if t.PilotDiscountPct < 0 || t.PilotDiscountPct > 100 {
		fe = append(fe, lessonplan.FieldError{Field: "pilot_discount_pct", Reason: "out_of_range"})
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira as condições comerciais", fe...)
	}
	return nil
}

// PlanPrice é o preço do plano comercial do nível, copiado para a proposta.
type PlanPrice struct {
	PlanID            string
	PlanVersion       int
	StudentPriceCents int64
	MinimumCents      int64
}

// Customer é a escola da proposta: copiada do cadastro quando SchoolID vem
// preenchido, ou digitada para uma escola que ainda não está no Didax.
type Customer struct {
	SchoolID     string
	Name         string
	LegalName    string
	CNPJ         string
	City         string
	UF           string
	ContactName  string
	ContactEmail string
	ContactPhone string
}

// Terms são as condições comerciais.
type Terms struct {
	Mode    string
	Package string
	// PlanID e PlanVersion: plano comercial de onde vieram o preço e o mínimo.
	PlanID      string
	PlanVersion int
	// Students: alunos ativos previstos (base da cobrança por aluno).
	Students int
	// StudentPriceCents e MinimumCents vêm do plano (por mês).
	StudentPriceCents int64
	MinimumCents      int64
	// SetupFeeCents vem das condições; cobrado na primeira mensalidade, salvo piloto.
	SetupFeeCents int64
	// Upfront: pagamento anual à vista, com UpfrontDiscountPct de desconto.
	Upfront            bool
	UpfrontDiscountPct int
	// Pilot: escola-piloto (implantação isenta, PilotMonths meses com desconto).
	Pilot            bool
	PilotMonths      int
	PilotDiscountPct int
	// FixedCents é o valor fechado, no período de FixedPeriod.
	FixedCents  int64
	FixedPeriod string
	Months      int
	// ValidUntil é AAAA-MM-DD.
	ValidUntil string
	// Notes são as condições escritas para a escola (vão no PDF).
	Notes string
}

// Proposal é uma proposta comercial.
type Proposal struct {
	ID       string
	Number   int
	Customer Customer
	Terms    Terms
	Status   string
	Version  int
	// CreatedBy é o nome do operador que criou.
	CreatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
	SentAt    time.Time
	DecidedAt time.Time
	// ContractID é o contrato criado ao aplicar a proposta aceita a uma
	// escola (SPEC-024 CT-02); vazio enquanto não aplicada.
	ContractID string
	// Direct: proposta gerada pelo atalho "Cadastrar contrato" da escola,
	// para cliente que fechou fora do sistema. Nasce aceita, sem PDF
	// enviado; existe para o contrato não perder a origem (D1).
	Direct bool
}

// Totals é a conta da proposta.
type Totals struct {
	// GrossCents: alunos × preço por aluno (0 no valor fechado).
	GrossCents int64
	// MinimumApplied: o mínimo mensal foi cobrado no lugar de GrossCents.
	MinimumApplied bool
	// MonthlyCents é o valor mensal de tabela (no anual, o equivalente).
	MonthlyCents int64
	// AnnualCents é o valor cobrado por ano (à vista ou valor fechado anual); 0 nas demais formas.
	AnnualCents int64
	// UpfrontDiscountCents é o desconto à vista em cada ano.
	UpfrontDiscountCents int64
	// PilotMonths e PilotDiscountCents: meses com desconto de piloto e o desconto somado.
	PilotMonths        int
	PilotDiscountCents int64
	// SetupFeeCents é a implantação cobrada (0 no piloto).
	SetupFeeCents int64
	// TotalCents é a vigência inteira: mensalidades − piloto + implantação.
	TotalCents int64
}

// Compute faz a conta.
func (t Terms) Compute() Totals {
	var out Totals
	switch t.Mode {
	case ModeFixed:
		if t.FixedPeriod == PeriodYear {
			// Contrato de rede pública vem por ano: o mensal é só o equivalente.
			out.AnnualCents = t.FixedCents
			out.MonthlyCents = (t.FixedCents + 6) / 12
		} else {
			out.MonthlyCents = t.FixedCents
		}
	default:
		out.GrossCents = int64(t.Students) * t.StudentPriceCents
		out.MonthlyCents = out.GrossCents
		if out.MonthlyCents < t.MinimumCents {
			out.MonthlyCents, out.MinimumApplied = t.MinimumCents, true
		}
		if t.Upfront {
			year := out.MonthlyCents * 12
			out.UpfrontDiscountCents = (year*int64(t.UpfrontDiscountPct) + 50) / 100
			out.AnnualCents = year - out.UpfrontDiscountCents
		}
	}
	if out.AnnualCents > 0 {
		out.TotalCents = (out.AnnualCents*int64(t.Months) + 6) / 12
	} else {
		out.TotalCents = out.MonthlyCents * int64(t.Months)
		if t.Pilot {
			out.PilotMonths = min(t.PilotMonths, t.Months)
			out.PilotDiscountCents = PilotDiscount(out.MonthlyCents, t.PilotDiscountPct) * int64(out.PilotMonths)
			out.TotalCents -= out.PilotDiscountCents
		}
	}
	if !t.Pilot {
		out.SetupFeeCents = t.SetupFeeCents
	}
	out.TotalCents += out.SetupFeeCents
	return out
}

// PilotDiscount é o desconto de piloto numa mensalidade.
func PilotDiscount(monthlyCents int64, pct int) int64 {
	return (monthlyCents*int64(pct) + 50) / 100
}

// Normalize limpa espaços e o CNPJ e o telefone (só dígitos).
func (p *Proposal) Normalize() {
	c := &p.Customer
	for _, s := range []*string{&c.SchoolID, &c.Name, &c.LegalName, &c.City, &c.ContactName, &c.ContactEmail} {
		*s = strings.TrimSpace(*s)
	}
	c.UF = strings.ToUpper(strings.TrimSpace(c.UF))
	c.CNPJ = digits(c.CNPJ)
	c.ContactPhone = digits(c.ContactPhone)
	t := &p.Terms
	t.Notes = strings.TrimSpace(t.Notes)
	t.ValidUntil = strings.TrimSpace(t.ValidUntil)
	if t.Mode == ModeFixed {
		t.Upfront, t.Students = false, 0
		t.PlanID, t.PlanVersion, t.StudentPriceCents, t.MinimumCents = "", 0, 0, 0
		if t.FixedPeriod == "" {
			t.FixedPeriod = PeriodMonth
		}
	} else {
		t.FixedCents = 0
		t.FixedPeriod = ""
	}
	if !t.Upfront {
		t.UpfrontDiscountPct = 0
	}
	if !t.Pilot {
		t.PilotMonths, t.PilotDiscountPct = 0, 0
	}
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Validate confere a proposta para gravar o rascunho. Preço zerado é aceito
// no rascunho; enviar exige valor (ReadyToSend).
func (p *Proposal) Validate() error {
	c, t := p.Customer, p.Terms
	var fe []lessonplan.FieldError
	add := func(field, reason string) { fe = append(fe, lessonplan.FieldError{Field: field, Reason: reason}) }
	if c.Name == "" {
		add("customer.name", "required")
	}
	for field, v := range map[string]string{"customer.name": c.Name, "customer.legal_name": c.LegalName, "customer.city": c.City, "customer.contact_name": c.ContactName, "customer.contact_email": c.ContactEmail} {
		if utf8.RuneCountInString(v) > MaxText {
			add(field, "too_long")
		}
	}
	if c.CNPJ != "" && len(c.CNPJ) != 14 {
		add("customer.cnpj", "invalid")
	}
	if c.UF != "" && !school.ValidUF(c.UF) {
		add("customer.uf", "invalid")
	}
	if c.ContactEmail != "" {
		if a, err := mail.ParseAddress(c.ContactEmail); err != nil || a.Address != c.ContactEmail {
			add("customer.contact_email", "invalid")
		}
	}
	if c.ContactPhone != "" && (len(c.ContactPhone) < 10 || len(c.ContactPhone) > 11) {
		add("customer.contact_phone", "invalid")
	}
	if t.Mode != ModePerStudent && t.Mode != ModeFixed {
		add("terms.mode", "invalid")
	}
	if _, ok := school.PackageModules(t.Package); !ok {
		add("terms.package", "invalid")
	}
	if t.Mode == ModePerStudent && (t.Students < 1 || t.Students > MaxStudents) {
		add("terms.students", "out_of_range")
	}
	if t.FixedCents < 0 || t.FixedCents > MaxFixedCents {
		add("terms.fixed_value", "out_of_range")
	}
	if t.Mode == ModeFixed && t.FixedPeriod != PeriodMonth && t.FixedPeriod != PeriodYear {
		add("terms.fixed_period", "invalid")
	}
	if t.Upfront && t.Months%12 != 0 {
		add("terms.upfront", "months_not_yearly")
	}
	if t.Pilot && (t.Upfront || (t.Mode == ModeFixed && t.FixedPeriod == PeriodYear)) {
		add("terms.pilot", "annual_billing")
	}
	if t.Months < 1 || t.Months > MaxMonths {
		add("terms.months", "out_of_range")
	}
	if _, err := time.Parse(time.DateOnly, t.ValidUntil); err != nil {
		add("terms.valid_until", "invalid")
	}
	if utf8.RuneCountInString(t.Notes) > MaxNotes {
		add("terms.notes", "too_long")
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os campos da proposta", fe...)
	}
	return nil
}

// ApplyPrices copia para o rascunho o preço do plano do nível e as
// condições comerciais. plan nil: nível sem plano por aluno ativo.
func (p *Proposal) ApplyPrices(t PriceTable, plan *PlanPrice) {
	tr := &p.Terms
	tr.SetupFeeCents = t.SetupFeeCents
	if tr.Upfront {
		tr.UpfrontDiscountPct = t.UpfrontDiscountPct
	}
	if tr.Pilot {
		tr.PilotMonths, tr.PilotDiscountPct = t.PilotMonths, t.PilotDiscountPct
	}
	if tr.Mode == ModeFixed {
		return
	}
	tr.PlanID, tr.PlanVersion, tr.StudentPriceCents, tr.MinimumCents = "", 0, 0, 0
	if plan != nil {
		tr.PlanID, tr.PlanVersion, tr.StudentPriceCents, tr.MinimumCents = plan.PlanID, plan.PlanVersion, plan.StudentPriceCents, plan.MinimumCents
	}
}

// ReadyToSend diz o que falta para enviar.
func (p *Proposal) ReadyToSend() error {
	t := p.Terms
	if t.Mode == ModeFixed {
		if t.FixedCents <= 0 {
			return lessonplan.Invalid("informe o valor fechado antes de enviar",
				lessonplan.FieldError{Field: "terms.fixed_value", Reason: "required"})
		}
		return nil
	}
	if t.StudentPriceCents <= 0 {
		return lessonplan.Invalid("o nível escolhido está sem plano por aluno ativo: cadastre o preço em Planos antes de enviar",
			lessonplan.FieldError{Field: "terms.package", Reason: "unpriced"})
	}
	return nil
}

// Editable: só o rascunho muda. Proposta enviada é o que a escola recebeu;
// para mudar, duplica-se.
func (p *Proposal) Editable() bool { return p.Status == StatusDraft }

// Transition muda a situação: rascunho → enviada → aceita ou recusada.
func (p *Proposal) Transition(to string, now time.Time) error {
	switch {
	case p.Status == StatusDraft && to == StatusSent:
		if err := p.ReadyToSend(); err != nil {
			return err
		}
		p.SentAt = now
	case p.Status == StatusSent && (to == StatusAccepted || to == StatusDeclined):
		p.DecidedAt = now
	default:
		return lessonplan.Conflict(fmt.Sprintf("a proposta está %s e não pode passar para %s", p.Status, to))
	}
	p.Status = to
	p.UpdatedAt = now
	return nil
}

// Expired: enviada e com a validade já passada, no dia de hoje (fuso da escola).
func (p *Proposal) Expired(today string) bool {
	return p.Status == StatusSent && p.Terms.ValidUntil != "" && p.Terms.ValidUntil < today
}

// NumberLabel: 7 → "0007".
func NumberLabel(n int) string { return fmt.Sprintf("%04d", n) }

// PackageLabel é o nome do nível para a escola. Os níveis da escada antiga
// continuam com nome: proposta enviada antes da troca guarda o nível da época.
func PackageLabel(pkg string) string {
	switch pkg {
	case school.PackageCore:
		return "Core"
	case school.PackageGestao:
		return "Gestão"
	case "essencial":
		return "Essencial"
	case "engajamento":
		return "Engajamento"
	case "vida_escolar":
		return "Vida escolar"
	}
	return pkg
}

// VersionConflict: outra pessoa salvou antes (409).
func VersionConflict(what string) *lessonplan.Error {
	return &lessonplan.Error{Code: lessonplan.CodeVersionConflict,
		Message: what + " foi alterada por outra pessoa: recarregue para ver a versão atual"}
}
