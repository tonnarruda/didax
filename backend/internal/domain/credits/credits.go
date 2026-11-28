// Package credits define a unidade de cobrança da IA por escola (SPEC-018): a
// tabela de pesos por funcionalidade, o período mensal, os pacotes extras e as
// linhas do extrato.
package credits

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// WeightsVersion identifica a tabela de pesos em vigor. Mudou um peso, muda a
// versão: cada débito grava a versão que usou (SPEC-018 princípio 1).
const WeightsVersion = "2026-11-v1"

// MicroUSDPerCredit é o custo de referência de 1 crédito: US$ 0,02.
const MicroUSDPerCredit = 20_000

// weights é o peso de cada funcionalidade em créditos (SPEC-018 CR-01, D3).
// plano_perguntas (1) + plano_gerar (8) somam os 9 do fluxo completo da proposta.
var weights = map[usage.Feature]int{
	usage.FeaturePlanClarify:   1,
	usage.FeaturePlanGenerate:  8,
	usage.FeaturePlanTransform: 4,
	usage.FeaturePlanAnnual:    5,
	usage.FeaturePlanSequence:  5,
	usage.FeatureAssessment:    3,
	usage.FeatureMaterial:      5,
	usage.FeatureQuestions:     5,
	usage.FeatureFeedback:      5,
	usage.FeatureScanGrade:     5, // por arquivo
	usage.FeatureChat:          5, // por mensagem
}

// Weight devolve o peso da funcionalidade. ok é false para funcionalidade sem
// peso (inclusive FeatureUnknown): é erro de programação, não cobrança zero.
func Weight(f usage.Feature) (int, bool) {
	w, ok := weights[f]
	return w, ok
}

// brt é o horário de Brasília, fixo desde 2019 (mesmo critério de usage.Day).
var brt = time.FixedZone("BRT", -3*60*60)

// Period devolve o período (AAAA-MM) de t no horário de Brasília (CR-02).
func Period(t time.Time) string {
	return t.In(brt).Format("2006-01")
}

// PreviousPeriod devolve o mês anterior a period (AAAA-MM). Período inválido
// devolve vazio.
func PreviousPeriod(period string) string {
	t, err := time.Parse("2006-01", period)
	if err != nil {
		return ""
	}
	return t.AddDate(0, -1, 0).Format("2006-01")
}

// GrantValidity é a validade de um pacote a partir da liberação (CR-05).
const GrantValidity = 12 // meses

// MaxGrant é o teto de uma liberação (CR-10).
const MaxGrant = 100_000

// Reason é o motivo de uma liberação (CR-10).
type Reason string

const (
	ReasonSold         Reason = "pacote_vendido"
	ReasonCourtesy     Reason = "cortesia"
	ReasonPilot        Reason = "piloto"
	ReasonCompensation Reason = "compensacao"
)

// Valid indica se o motivo é conhecido.
func (r Reason) Valid() bool {
	switch r {
	case ReasonSold, ReasonCourtesy, ReasonPilot, ReasonCompensation:
		return true
	}
	return false
}

// Kind é o tipo de uma linha do extrato.
type Kind string

const (
	// KindDebit é a cobrança de uma ação.
	KindDebit Kind = "debit"
	// KindOverage é uma ação sem saldo em escola no modo sombra: registrada,
	// não bloqueada, sem origem de onde descontar.
	KindOverage Kind = "overage"
	// KindRefund devolve um débito (falha da IA, CR-07).
	KindRefund Kind = "refund"
	// KindGrant é a liberação de um pacote (CR-10).
	KindGrant Kind = "grant"
	// KindAdjust tira créditos de um pacote liberado por engano (CR-10).
	KindAdjust Kind = "adjust"
)

// Packages é o catálogo de pacotes extras (CR-05).
var Packages = map[string]int{"P": 500, "M": 1500, "G": 5000}

// Origens de um débito: a franquia do mês, um pacote ("grant:<id>") ou nenhuma.
const (
	SourceAllowance = "allowance"
	SourceOverage   = "overage"
	sourceGrant     = "grant:"
)

// GrantSource devolve a origem de um débito feito no pacote id.
func GrantSource(id string) string { return sourceGrant + id }

// GrantID devolve o ID do pacote de uma origem, ou "" se não for de pacote.
func GrantID(source string) string {
	if len(source) > len(sourceGrant) && source[:len(sourceGrant)] == sourceGrant {
		return source[len(sourceGrant):]
	}
	return ""
}

// Grant é um pacote de créditos extras liberado pelo operador (CR-05, CR-10).
type Grant struct {
	ID         string
	TenantID   string
	Credits    int
	Remaining  int
	Reason     Reason
	Note       string
	OperatorID string
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// Usable indica se o pacote ainda vale em now e tem saldo.
func (g Grant) Usable(now time.Time) bool {
	return g.Remaining > 0 && now.Before(g.ExpiresAt)
}

// NewGrant monta um pacote válido por GrantValidity meses.
func NewGrant(id, tenantID string, amount int, reason Reason, note, operatorID string, now time.Time) (Grant, error) {
	if amount < 1 || amount > MaxGrant {
		return Grant{}, lessonplan.Invalid("quantidade de créditos deve ficar entre 1 e 100.000",
			lessonplan.FieldError{Field: "credits", Reason: "out_of_range"})
	}
	if !reason.Valid() {
		return Grant{}, lessonplan.Invalid("motivo da liberação inválido",
			lessonplan.FieldError{Field: "reason", Reason: "invalid"})
	}
	if tenantID == "" {
		return Grant{}, lessonplan.Invalid("escola é obrigatória",
			lessonplan.FieldError{Field: "tenant_id", Reason: "required"})
	}
	return Grant{
		ID: id, TenantID: tenantID, Credits: amount, Remaining: amount,
		Reason: reason, Note: note, OperatorID: operatorID,
		CreatedAt: now, ExpiresAt: now.AddDate(0, GrantValidity, 0),
	}, nil
}

// Entry é uma linha imutável do extrato (SPEC-018 princípio 4). O ID é a chave
// de idempotência: gravar a mesma linha duas vezes é recusado pelo repositório.
type Entry struct {
	ID             string
	TenantID       string
	UserID         string
	Period         string
	Kind           Kind
	Feature        usage.Feature
	Credits        int // sempre positivo; o Kind diz o sentido
	Source         string
	WeightsVersion string
	Reason         Reason
	Note           string
	OperatorID     string
	At             time.Time
}

// PeriodState é a franquia de uma escola num mês (CR-04). A franquia é
// PerTeacher × professores que estiveram ativos no mês: entrar soma, sair não
// desconta.
type PeriodState struct {
	TenantID   string
	Period     string
	PerTeacher int
	Teachers   []string
	Allowance  int
	Used       int
	CreatedAt  time.Time
}

// Remaining é o que sobra da franquia (nunca negativo: o débito pode passar
// da franquia em até uma ação, D6).
func (p PeriodState) Remaining() int {
	if p.Used >= p.Allowance {
		return 0
	}
	return p.Allowance - p.Used
}

// MaxTeacherCap é o maior teto mensal por professor que a coordenação pode definir.
const MaxTeacherCap = 100_000

// CapOverride é o teto de um professor definido pela coordenação, no lugar do
// padrão da escola (CR-18): um valor ou "sem limite".
type CapOverride struct {
	Unlimited bool
	Value     int
}

// TeacherCaps são os tetos mensais por professor de uma escola (CR-18). O
// saldo continua único: o teto só limita quanto do saldo um professor gasta.
type TeacherCaps struct {
	// Default é o teto padrão da escola; nil = sem teto padrão.
	Default   *int
	Overrides map[string]CapOverride
	UpdatedBy string
	UpdatedAt time.Time
}

// Origem do teto efetivo de um professor.
const (
	CapSourceNone       = ""           // sem teto
	CapSourceDefault    = "padrao"     // teto padrão da escola
	CapSourceIndividual = "individual" // definido para o professor
)

// For devolve o teto efetivo do professor (nil = sem limite) e de onde ele vem.
func (c TeacherCaps) For(userID string) (*int, string) {
	if o, ok := c.Overrides[userID]; ok {
		if o.Unlimited {
			return nil, CapSourceIndividual
		}
		v := o.Value
		return &v, CapSourceIndividual
	}
	if c.Default != nil {
		v := *c.Default
		return &v, CapSourceDefault
	}
	return nil, CapSourceNone
}

// ValidCap confere um teto definido pela coordenação.
func ValidCap(v int) error {
	if v < 0 || v > MaxTeacherCap {
		return lessonplan.Invalid("o teto deve ficar entre 0 e 100.000 créditos",
			lessonplan.FieldError{Field: "cap", Reason: "out_of_range"})
	}
	return nil
}
