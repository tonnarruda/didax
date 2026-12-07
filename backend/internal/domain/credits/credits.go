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
const WeightsVersion = "2026-12-v1"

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
	// Recuperação (F2-07): uma avaliação gerada, mesmo custo.
	usage.FeatureRecovery:  3,
	usage.FeatureQuestions: 5,
	// Quiz ao vivo (SPEC-020): gerar custa como gerar questões; pedir uma
	// mudança reescreve um quiz já pronto, mais curto.
	usage.FeatureQuiz:     5,
	usage.FeatureQuizEdit: 3,
	usage.FeatureFeedback: 5,
	// Por arquivo. 2 desde 2026-12-v1 (era 5): no teste em produção uma prova
	// de 3 páginas custou ~US$ 0,0015 no Haiku 5.5, e com 5 o professor não
	// corrigia uma turma de 20 dentro da cota.
	usage.FeatureScanGrade: 2,
	// Discursivas de uma submissão online no "Corrigir pelo gabarito": só
	// texto, sem imagem, por isso abaixo do scan. Prova só com objetivas ou
	// com as discursivas em branco não chama a IA e não cobra (2026-11-v2).
	usage.FeatureOpenGrade: 3,
	usage.FeatureChat:      5, // por mensagem
}

// Weights devolve uma cópia da tabela de pesos, para mostrar ao usuário quanto
// custa cada ação.
func Weights() map[usage.Feature]int {
	out := make(map[usage.Feature]int, len(weights))
	for f, w := range weights {
		out[f] = w
	}
	return out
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

// PeriodState é a franquia de uma escola num mês (CR-04). Allowance espelha a
// franquia mensal da escola a cada sincronização: mudar a configuração vale no
// mês corrente; Used é o que já foi gasto.
type PeriodState struct {
	TenantID  string
	Period    string
	Allowance int
	Used      int
	CreatedAt time.Time
}

// Remaining é o que sobra da franquia (nunca negativo: a franquia pode ser
// reduzida no meio do mês abaixo do que já foi usado).
func (p PeriodState) Remaining() int {
	if p.Used >= p.Allowance {
		return 0
	}
	return p.Allowance - p.Used
}

// MaxTeacherCap é o maior valor de limite ou extra que a coordenação informa.
const MaxTeacherCap = 100_000

// Quota é a cota automática de cada professor: a franquia mensal da escola
// dividida igualmente entre os professores ativos que estão na divisão,
// arredondada para baixo (CR-18). Sem professor na divisão, a cota é zero.
func Quota(monthly, teachers int) int {
	if teachers <= 0 || monthly <= 0 {
		return 0
	}
	return monthly / teachers
}

// CapOverride é o limite que a coordenação definiu para um professor, sempre
// menor ou igual à cota automática (CR-18).
type CapOverride struct {
	Value int
}

// Extra é o crédito extra que a coordenação liberou para um professor num
// mês. Ele é gasto só dos pacotes da escola, depois da cota (CR-18).
type Extra struct {
	Period  string
	Credits int
}

// TeacherCaps são os limites e extras por professor de uma escola (CR-18).
type TeacherCaps struct {
	Overrides map[string]CapOverride
	Extras    map[string]Extra
	// Members são os professores que dividem a franquia. Professor criado
	// depois que a lista existe fica fora, com cota zero, até a coordenação
	// liberar: entrar professor não tira crédito de quem já está na divisão.
	// MembersSet false: lista ainda não gravada (escola anterior à regra).
	Members    map[string]bool
	MembersSet bool
	// Transfers é o saldo líquido das transferências entre professores, por
	// período (AAAA-MM) e professor: positivo recebeu, negativo enviou. Vale
	// só no mês em que foi feita; o limite permanente não muda.
	Transfers map[string]map[string]int
	UpdatedBy string
	UpdatedAt time.Time
}

// Moved devolve o saldo das transferências do professor no período.
func (c TeacherCaps) Moved(userID, period string) int {
	return c.Transfers[period][userID]
}

// Transfer é a coordenação passando créditos da cota de um professor que não
// vai usá-los para outro, no mês corrente. Não mexe na franquia da escola:
// baixa o teto de quem envia e sobe o de quem recebe.
type Transfer struct {
	Period  string
	From    string
	To      string
	Credits int
	By      string
	At      time.Time
}

// InSplit diz se o professor divide a franquia.
func (c TeacherCaps) InSplit(userID string) bool {
	return !c.MembersSet || c.Members[userID]
}

// SplitCount conta os professores ativos que dividem a franquia.
func (c TeacherCaps) SplitCount(activeIDs []string) int {
	n := 0
	for _, id := range activeIDs {
		if c.InSplit(id) {
			n++
		}
	}
	return n
}

// Origem da parte base do teto de um professor.
const (
	CapSourceAuto       = "automatico" // cota automática (franquia ÷ professores)
	CapSourceIndividual = "individual" // limite menor definido pela coordenação
	CapSourcePending    = "aguardando" // professor novo: sem cota até a coordenação liberar
)

// TeacherCap é o teto efetivo de um professor no mês.
type TeacherCap struct {
	// Base é o que o professor gasta da franquia: a cota ou o limite menor.
	Base   int
	Source string
	// Moved é o saldo das transferências do mês: soma (recebeu) ou tira
	// (enviou) da parte que sai da franquia.
	Moved int
	// Extra é o que ele pode gastar dos pacotes além da base, neste mês.
	Extra int
}

// Franchise é o que o professor gasta da franquia no mês: base mais
// transferências, nunca negativo (a cota pode cair depois de enviar).
func (t TeacherCap) Franchise() int { return max(t.Base+t.Moved, 0) }

// Total é o teto do mês: franquia (base + transferências) mais extra.
func (t TeacherCap) Total() int { return t.Franchise() + t.Extra }

// For devolve o teto do professor no período, dada a cota automática. Um
// limite maior que a cota (a cota caiu porque saiu da franquia) vale a cota.
// Professor fora da divisão tem base zero e só gasta o extra.
func (c TeacherCaps) For(userID string, quota int, period string) TeacherCap {
	tc := TeacherCap{Base: quota, Source: CapSourceAuto}
	if !c.InSplit(userID) {
		tc = TeacherCap{Base: 0, Source: CapSourcePending}
	} else if o, ok := c.Overrides[userID]; ok && o.Value < quota {
		tc.Base, tc.Source = o.Value, CapSourceIndividual
	}
	if e, ok := c.Extras[userID]; ok && e.Period == period {
		tc.Extra = e.Credits
	}
	tc.Moved = c.Moved(userID, period)
	return tc
}

// ValidCap confere um limite ou extra informado pela coordenação.
func ValidCap(v int) error {
	if v < 0 || v > MaxTeacherCap {
		return lessonplan.Invalid("o valor deve ficar entre 0 e 100.000 créditos",
			lessonplan.FieldError{Field: "cap", Reason: "out_of_range"})
	}
	return nil
}
