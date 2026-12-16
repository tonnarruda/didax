// Package proposal é a proposta comercial que o backoffice monta para uma
// escola: nível de módulos, Letramento, professores, preço e franquia de IA.
//
// Valores em centavos de real. A tabela de preços é única para o Didax; a
// proposta copia os preços dela a cada vez que o rascunho é salvo e os
// congela quando é enviada, para o PDF entregue à escola não mudar depois.
package proposal

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Forma de cobrança.
const (
	// ModePerTeacher: professores × (preço do nível + Letramento), com desconto.
	ModePerTeacher = "por_professor"
	// ModeFixed: valor fechado, digitado por mês ou por ano (ex.: prefeitura).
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
	MaxPriceCents   = 100_000_000    // R$ 1 milhão por professor
	MaxFixedCents   = 10_000_000_000 // R$ 100 milhões no valor fechado (mês ou ano)
	MaxTeachers     = 5_000
	MaxCredits      = 10_000 // por professor por mês
	MaxMonths       = 60
	MaxNotes        = 2_000
	MaxText         = 200
	DefaultMonths   = 12
	DefaultValidity = 5 // dias até a validade de uma proposta nova (SPEC-026 PR-01)
	// DefaultCreditsPerTeacher é a franquia sugerida por professor por mês
	// (prd/cobranca-ia-v2.md: 300, a medir no piloto).
	DefaultCreditsPerTeacher = 300
	// DefaultBRLPerUSDCents é o câmbio de referência: R$ 6,00.
	DefaultBRLPerUSDCents = 600
	// AIShareLimitPct: o custo máximo de IA não deve passar de 15% do valor
	// mensal (regra de margem de prd/cobranca-ia.md). Só alerta o operador.
	AIShareLimitPct = 15
)

// PriceTable é a tabela de preços do Didax, por professor por mês.
type PriceTable struct {
	// Levels: preço por nível (school.Package*), em centavos.
	Levels map[string]int64
	// Letramento é somado ao nível quando a proposta inclui o módulo.
	Letramento int64
	// CreditsPerTeacher é a franquia de IA sugerida para cada professor.
	CreditsPerTeacher int
	// BRLPerUSDCents é o câmbio usado para estimar o custo da IA.
	BRLPerUSDCents int64
	Version        int
	UpdatedAt      time.Time
}

// DefaultTable é a tabela antes de alguém configurar: preços zerados.
func DefaultTable() PriceTable {
	return PriceTable{
		Levels:            map[string]int64{},
		CreditsPerTeacher: DefaultCreditsPerTeacher,
		BRLPerUSDCents:    DefaultBRLPerUSDCents,
	}
}

// Current traduz os níveis da escada antiga para os atuais (Essencial → Core,
// Vida escolar → Gestão) e descarta o que não tem equivalente (Engajamento
// sozinho). Nível atual já gravado vence o antigo. A tabela volta nova.
func (t PriceTable) Current() PriceTable {
	levels := make(map[string]int64, len(t.Levels))
	for pkg, price := range t.Levels {
		if _, ok := school.PackageModules(pkg); ok {
			levels[pkg] = price
		}
	}
	for pkg, price := range t.Levels {
		if cur, ok := school.LegacyPackage(pkg); ok {
			if _, set := levels[cur]; !set {
				levels[cur] = price
			}
		}
	}
	t.Levels = levels
	return t
}

// LevelPrice devolve o preço de um nível; 0 se não configurado.
func (t PriceTable) LevelPrice(pkg string) int64 { return t.Levels[pkg] }

// Validate confere a tabela antes de gravar.
func (t PriceTable) Validate() error {
	var fe []lessonplan.FieldError
	for _, pkg := range school.PackageNames() {
		if p := t.Levels[pkg]; p < 0 || p > MaxPriceCents {
			fe = append(fe, lessonplan.FieldError{Field: "levels." + pkg, Reason: "out_of_range"})
		}
	}
	for pkg := range t.Levels {
		if _, ok := school.PackageModules(pkg); !ok {
			fe = append(fe, lessonplan.FieldError{Field: "levels." + pkg, Reason: "invalid"})
		}
	}
	if t.Letramento < 0 || t.Letramento > MaxPriceCents {
		fe = append(fe, lessonplan.FieldError{Field: "letramento", Reason: "out_of_range"})
	}
	if t.CreditsPerTeacher < 0 || t.CreditsPerTeacher > MaxCredits {
		fe = append(fe, lessonplan.FieldError{Field: "credits_per_teacher", Reason: "out_of_range"})
	}
	if t.BRLPerUSDCents < 100 || t.BRLPerUSDCents > 5_000 {
		fe = append(fe, lessonplan.FieldError{Field: "brl_per_usd", Reason: "out_of_range"})
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os valores da tabela de preços", fe...)
	}
	return nil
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
	Fluency bool
	// LetramentoTeachers: quantos professores têm o Letramento (em geral os
	// de Língua Portuguesa). Só com Fluency; 1 a Teachers.
	LetramentoTeachers int
	Teachers           int
	// LevelPriceCents e LetramentoPriceCents vêm da tabela (por professor/mês).
	LevelPriceCents      int64
	LetramentoPriceCents int64
	// DiscountPct vale só por professor (0 a 100).
	DiscountPct int
	// FixedCents é o valor fechado, no período de FixedPeriod.
	FixedCents        int64
	FixedPeriod       string
	CreditsPerTeacher int
	BRLPerUSDCents    int64
	Months            int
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
	UnitCents int64 // preço do nível por professor por mês
	// LetramentoCents é o Letramento no mês: preço × professores com ele.
	LetramentoCents int64
	GrossCents      int64 // mensal antes do desconto
	DiscountCents   int64
	MonthlyCents    int64
	TotalCents      int64 // mensal × meses (ou anual × meses ÷ 12)
	// AnnualCents é o valor fechado anual; 0 nas demais formas.
	AnnualCents int64
	// MonthlyCredits é a franquia de IA da escola no mês.
	MonthlyCredits int
	// AICostCents é o custo de IA do Didax com a franquia toda usada.
	AICostCents int64
	// AISharePct é AICostCents ÷ MonthlyCents, arredondado; 0 sem valor.
	AISharePct int
}

// LetramentoTeachersOrAll: os professores com Letramento; proposta salva
// antes do campo existir vale para todos.
func (t Terms) LetramentoTeachersOrAll() int {
	if !t.Fluency {
		return 0
	}
	if t.LetramentoTeachers <= 0 {
		return t.Teachers
	}
	return t.LetramentoTeachers
}

// Compute faz a conta.
func (t Terms) Compute() Totals {
	var out Totals
	switch t.Mode {
	case ModeFixed:
		if t.FixedPeriod == PeriodYear {
			// Contrato de prefeitura vem por ano: o total sai do valor
			// anual (12 meses = o valor digitado, sem centavo de
			// arredondamento) e o mensal é só o equivalente.
			out.AnnualCents = t.FixedCents
			out.TotalCents = (t.FixedCents*int64(t.Months) + 6) / 12
			out.MonthlyCents = (t.FixedCents + 6) / 12
			out.GrossCents = out.MonthlyCents
			break
		}
		out.MonthlyCents = t.FixedCents
		out.GrossCents = t.FixedCents
	default:
		out.UnitCents = t.LevelPriceCents
		if t.Fluency {
			out.LetramentoCents = t.LetramentoPriceCents * int64(t.LetramentoTeachersOrAll())
		}
		out.GrossCents = out.UnitCents*int64(t.Teachers) + out.LetramentoCents
		out.DiscountCents = (out.GrossCents*int64(t.DiscountPct) + 50) / 100
		out.MonthlyCents = out.GrossCents - out.DiscountCents
	}
	if out.AnnualCents == 0 {
		out.TotalCents = out.MonthlyCents * int64(t.Months)
	}
	out.MonthlyCredits = t.Teachers * t.CreditsPerTeacher
	// créditos × US$ 0,009 × câmbio: micro-dólares × centavos/US$ ÷ 1e6.
	out.AICostCents = (int64(out.MonthlyCredits)*credits.MicroUSDPerCredit*t.BRLPerUSDCents + 500_000) / 1_000_000
	if out.MonthlyCents > 0 {
		out.AISharePct = int((out.AICostCents*100 + out.MonthlyCents/2) / out.MonthlyCents)
	}
	return out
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
	p.Terms.Notes = strings.TrimSpace(p.Terms.Notes)
	if !p.Terms.Fluency {
		p.Terms.LetramentoTeachers = 0
	}
	p.Terms.ValidUntil = strings.TrimSpace(p.Terms.ValidUntil)
	if p.Terms.Mode == ModeFixed {
		p.Terms.DiscountPct = 0
		if p.Terms.FixedPeriod == "" {
			p.Terms.FixedPeriod = PeriodMonth
		}
	} else {
		p.Terms.FixedCents = 0
		p.Terms.FixedPeriod = ""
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
	if t.Mode != ModePerTeacher && t.Mode != ModeFixed {
		add("terms.mode", "invalid")
	}
	if _, ok := school.PackageModules(t.Package); !ok {
		add("terms.package", "invalid")
	}
	if t.Teachers < 1 || t.Teachers > MaxTeachers {
		add("terms.teachers", "out_of_range")
	}
	if t.Fluency && (t.LetramentoTeachers < 1 || t.LetramentoTeachers > t.Teachers) {
		add("terms.letramento_teachers", "out_of_range")
	}
	if t.DiscountPct < 0 || t.DiscountPct > 100 {
		add("terms.discount_pct", "out_of_range")
	}
	if t.FixedCents < 0 || t.FixedCents > MaxFixedCents {
		add("terms.fixed_value", "out_of_range")
	}
	if t.Mode == ModeFixed && t.FixedPeriod != PeriodMonth && t.FixedPeriod != PeriodYear {
		add("terms.fixed_period", "invalid")
	}
	if t.CreditsPerTeacher < 0 || t.CreditsPerTeacher > MaxCredits {
		add("terms.credits_per_teacher", "out_of_range")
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

// ApplyPrices copia os preços da tabela para o rascunho.
func (p *Proposal) ApplyPrices(t PriceTable) {
	p.Terms.LevelPriceCents = t.LevelPrice(p.Terms.Package)
	p.Terms.LetramentoPriceCents = t.Letramento
	p.Terms.BRLPerUSDCents = t.BRLPerUSDCents
}

// ReadyToSend diz o que falta para enviar: valor mensal e preço de cada
// parte cobrada por professor.
func (p *Proposal) ReadyToSend() error {
	t := p.Terms
	if t.Mode == ModeFixed {
		if t.FixedCents <= 0 {
			return lessonplan.Invalid("informe o valor fechado antes de enviar",
				lessonplan.FieldError{Field: "terms.fixed_value", Reason: "required"})
		}
		return nil
	}
	if t.LevelPriceCents <= 0 {
		return lessonplan.Invalid("o nível escolhido está sem preço na tabela: defina o preço antes de enviar",
			lessonplan.FieldError{Field: "terms.package", Reason: "unpriced"})
	}
	if t.Fluency && t.LetramentoPriceCents <= 0 {
		return lessonplan.Invalid("o Letramento está sem preço na tabela: defina o preço antes de enviar",
			lessonplan.FieldError{Field: "terms.fluency", Reason: "unpriced"})
	}
	if t.DiscountPct >= 100 {
		return lessonplan.Invalid("com 100% de desconto a proposta fica sem valor",
			lessonplan.FieldError{Field: "terms.discount_pct", Reason: "out_of_range"})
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
