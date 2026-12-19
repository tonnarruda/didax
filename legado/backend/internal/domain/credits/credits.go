// Package credits define a unidade de cobrança da IA por escola (SPEC-018): a
// tabela de pesos por funcionalidade, o período mensal, os pacotes extras e as
// linhas do extrato.
package credits

import (
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// WeightsVersion identifica a tabela de pesos em vigor. Mudou um peso, muda a
// versão: cada débito grava a versão que usou (SPEC-018 princípio 1).
const WeightsVersion = "2026-12-v10"

// MicroUSDPerCredit é o custo de referência de 1 crédito: US$ 0,009 (decisão
// de 16/12/2026). Acima dele, a calibração acusa peso baixo; abaixo da metade,
// peso alto. A proposta estima o custo máximo de IA com ele.
const MicroUSDPerCredit = 9_000

// weights é o peso de cada funcionalidade em créditos (SPEC-018 CR-01, D3),
// pela revisão de dez/2026 (prd/revisao-precos-ia.md): o peso cobre o custo
// de um uso grande, ação barata custa 1, e onde o custo cresce com a
// quantidade a cobrança acompanha (QuestionBatch e BlockSize).
var weights = map[usage.Feature]int{
	usage.FeaturePlanClarify:   1,
	usage.FeaturePlanGenerate:  6,
	usage.FeaturePlanTransform: 1,
	usage.FeaturePlanAnnual:    7,
	usage.FeaturePlanSequence:  5,
	// Gerar questões, prova e recuperação: por lote de até QuestionBatch
	// questões, que é como a IA gera (um lote por chamada, em paralelo).
	usage.FeatureQuestions:  4,
	usage.FeatureAssessment: 4,
	usage.FeatureRecovery:   4,
	usage.FeatureMaterial:   1,
	usage.FeatureQuiz:       2,
	usage.FeatureQuizEdit:   2,
	usage.FeatureFeedback:   1,
	// Correção por foto e de discursivas no Sonnet 5.5 (QA IA-PROFESSOR,
	// dez/2026): por folha e por entrega, sem bloco. A folha importada custa
	// cerca de US$ 0,039 (leitura mais as discursivas, que já estão no peso da
	// folha) e a entrega online cerca de US$ 0,0145. Pesos de transição de
	// prd/calibracao-creditos-ia.md, até a redução de custo ser medida.
	usage.FeatureScanGrade: 3,
	usage.FeatureOpenGrade: 2,
	// Correção por questão para a turma (P3, RN-P3-27): por bloco de até 10
	// respostas novas enviadas à IA. Resposta em cache, em branco ou repetida
	// no grupo não conta. ~US$ 0,008 por bloco no Sonnet 5.5 (estimativa
	// do PRD; fixar depois da medição com chamada real, pendência 18.2).
	usage.FeatureOpenGradeBatch: 1,
	// Transcrição da página de respostas discursivas (PRD correcao-unificada,
	// RN-U10): 1 por bloco de 10 páginas (blockSizes).
	usage.FeatureTranscription: 1,
	usage.FeatureChat:          1, // por mensagem
	// Letramento (SPEC-023), PROVISÓRIOS até medir o custo com o conjunto de
	// referência (D4 do tasks.md): proposta e correção no Sonnet, transcrição
	// no Haiku com imagem.
	usage.FeatureLiteracyPrompt:     3,
	usage.FeatureLiteracyTranscribe: 1, // por produção manuscrita
	usage.FeatureLiteracyEvaluate:   8, // por versão corrigida (produção textual, Sonnet 5.5: ~US$ 0,03)
	usage.FeatureLiteracyEnem:       4, // por versão corrigida (matriz ENEM, Haiku 5.5: ~US$ 0,002)
}

// codeTable é uma tabela que já foi o padrão do código, com a data em que
// passou a valer (commit que a trouxe).
type codeTable struct {
	version string
	since   time.Time
	weights map[usage.Feature]int
}

// pastCodeTables são as tabelas que já foram o padrão do código, da mais
// antiga para a mais nova. Cobranças antigas gravaram só a versão; quando ela
// nunca foi salva no banco, ou a tabela salva não tinha a funcionalidade (que
// herdava o peso do código), a calibração precisa do peso daquela época para
// contar os usos. Tirado do histórico do git; nunca editar uma já publicada.
var pastCodeTables = []codeTable{
	{"2026-11-v1", time.Date(2026, 11, 28, 20, 8, 46, 0, time.UTC), map[usage.Feature]int{
		usage.FeaturePlanClarify: 1, usage.FeaturePlanGenerate: 8, usage.FeaturePlanTransform: 4, usage.FeaturePlanAnnual: 5,
		usage.FeaturePlanSequence: 5, usage.FeatureAssessment: 3, usage.FeatureMaterial: 5, usage.FeatureQuestions: 5,
		usage.FeatureFeedback: 5, usage.FeatureScanGrade: 5, usage.FeatureChat: 5,
	}},
	{"2026-11-v2", time.Date(2026, 11, 29, 4, 5, 12, 0, time.UTC), map[usage.Feature]int{
		usage.FeaturePlanClarify: 1, usage.FeaturePlanGenerate: 8, usage.FeaturePlanTransform: 4, usage.FeaturePlanAnnual: 5,
		usage.FeaturePlanSequence: 5, usage.FeatureAssessment: 3, usage.FeatureMaterial: 5, usage.FeatureQuestions: 5,
		usage.FeatureFeedback: 5, usage.FeatureScanGrade: 5, usage.FeatureOpenGrade: 3, usage.FeatureChat: 5,
	}},
	{"2026-12-v1", time.Date(2026, 12, 2, 2, 1, 30, 0, time.UTC), map[usage.Feature]int{
		usage.FeaturePlanClarify: 1, usage.FeaturePlanGenerate: 8, usage.FeaturePlanTransform: 4, usage.FeaturePlanAnnual: 5,
		usage.FeaturePlanSequence: 5, usage.FeatureAssessment: 3, usage.FeatureMaterial: 5, usage.FeatureRecovery: 3,
		usage.FeatureQuestions: 5, usage.FeatureQuiz: 5, usage.FeatureQuizEdit: 3, usage.FeatureFeedback: 5,
		usage.FeatureScanGrade: 2, usage.FeatureOpenGrade: 3, usage.FeatureChat: 5,
	}},
	{"2026-12-v8", time.Date(2026, 12, 9, 21, 12, 33, 0, time.UTC), map[usage.Feature]int{
		usage.FeaturePlanClarify: 1, usage.FeaturePlanGenerate: 6, usage.FeaturePlanTransform: 1, usage.FeaturePlanAnnual: 7,
		usage.FeaturePlanSequence: 5, usage.FeatureQuestions: 4, usage.FeatureAssessment: 4, usage.FeatureRecovery: 4,
		usage.FeatureMaterial: 1, usage.FeatureQuiz: 2, usage.FeatureQuizEdit: 2, usage.FeatureFeedback: 1,
		usage.FeatureScanGrade: 1, usage.FeatureOpenGrade: 1, usage.FeatureChat: 1,
		usage.FeatureLiteracyPrompt: 3, usage.FeatureLiteracyTranscribe: 1, usage.FeatureLiteracyEvaluate: 4,
	}},
	{"2026-12-v9", time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC), map[usage.Feature]int{
		usage.FeaturePlanClarify: 1, usage.FeaturePlanGenerate: 6, usage.FeaturePlanTransform: 1, usage.FeaturePlanAnnual: 7,
		usage.FeaturePlanSequence: 5, usage.FeatureQuestions: 4, usage.FeatureAssessment: 4, usage.FeatureRecovery: 4,
		usage.FeatureMaterial: 1, usage.FeatureQuiz: 2, usage.FeatureQuizEdit: 2, usage.FeatureFeedback: 1,
		usage.FeatureScanGrade: 3, usage.FeatureOpenGrade: 2, usage.FeatureChat: 1,
		usage.FeatureLiteracyPrompt: 3, usage.FeatureLiteracyTranscribe: 1, usage.FeatureLiteracyEvaluate: 8,
		usage.FeatureLiteracyEnem: 4,
	}},
}

// currentCodeSince é quando a tabela de hoje (WeightsVersion) passou a valer.
var currentCodeSince = time.Date(2026, 12, 16, 23, 0, 0, 0, time.UTC)

// CodeWeight devolve o peso de f na tabela do código da versão version: a de
// hoje (WeightsVersion) ou uma antiga. ok é falso para versão desconhecida.
func CodeWeight(version string, f usage.Feature) (int, bool) {
	if version == WeightsVersion {
		w, ok := weights[f]
		return w, ok
	}
	for _, t := range pastCodeTables {
		if t.version == version {
			w, ok := t.weights[f]
			return w, ok
		}
	}
	return 0, false
}

// CodeWeightAt devolve o peso de f na tabela do código que valia no instante
// at: é o peso que uma tabela gravada sem f herdava naquele momento.
func CodeWeightAt(at time.Time, f usage.Feature) (int, bool) {
	if !at.Before(currentCodeSince) {
		w, ok := weights[f]
		return w, ok
	}
	for i := len(pastCodeTables) - 1; i >= 0; i-- {
		if t := pastCodeTables[i]; !at.Before(t.since) {
			w, ok := t.weights[f]
			return w, ok
		}
	}
	w, ok := pastCodeTables[0].weights[f]
	return w, ok
}

// QuestionBatch é o tamanho do lote de questões cobrado pelo peso.
const QuestionBatch = 10

// QuestionBatches é quantos lotes uma geração de count questões cobra (mínimo 1).
func QuestionBatches(count int) int {
	if count < 1 {
		return 1
	}
	return (count + QuestionBatch - 1) / QuestionBatch
}

// blockSizes: funcionalidades cobradas por bloco de usos do professor no mês.
// O peso vale por bloco: o primeiro uso abre o bloco e paga; os seguintes, até
// completar o bloco, não pagam.
// Desde a v9 a correção por foto e a de discursivas são cobradas por folha e
// por entrega (no Sonnet, o bloco cobrava menos que o custo). A leitura da
// página de respostas discursivas é barata (US$ 0,00032 por página, medida
// em 16/12/2026): 1 crédito a cada 10 páginas do professor no mês (PRD
// correcao-unificada, RN-U10, decisão do Ton de 16/12/2026).
var blockSizes = map[usage.Feature]int{
	usage.FeatureTranscription: 10,
}

// BlockSize devolve o tamanho do bloco da funcionalidade; 1 sem bloco.
func BlockSize(f usage.Feature) int {
	if n := blockSizes[f]; n > 1 {
		return n
	}
	return 1
}

// BlockSizes devolve uma cópia dos tamanhos de bloco, para mostrar ao usuário.
func BlockSizes() map[usage.Feature]int {
	out := make(map[usage.Feature]int, len(blockSizes))
	for f, n := range blockSizes {
		out[f] = n
	}
	return out
}

// BlocksOpened é quantos blocos de size usos existem a mais com after usos do
// que com before (negativo se diminuiu). Usos abaixo de zero contam como zero.
func BlocksOpened(before, after, size int) int {
	blocks := func(n int) int {
		if n <= 0 {
			return 0
		}
		return (n + size - 1) / size
	}
	return blocks(after) - blocks(before)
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

// MaxTeacherCap é o maior valor que a coordenação libera para um professor.
const MaxTeacherCap = 100_000

// Quota é a antiga cota automática: a franquia dividida igualmente entre os
// professores da divisão, arredondada para baixo. Só a migração para a
// liberação explícita (CR-18) ainda a usa.
func Quota(monthly, teachers int) int {
	if teachers <= 0 || monthly <= 0 {
		return 0
	}
	return monthly / teachers
}

// CapOverride é o limite menor da regra antiga, lido só na migração.
type CapOverride struct {
	Value int
}

// Extra é o crédito extra mensal da regra antiga. Não se cria mais: o que já
// foi liberado vale até o fim do mês em que foi dado.
type Extra struct {
	Period  string
	Credits int
}

// TeacherCaps são os créditos que a coordenação liberou para cada professor
// da escola (CR-18) e as transferências do mês (CR-19).
type TeacherCaps struct {
	// Allocations é o que cada professor recebe por mês, fixo até a
	// coordenação mudar. Professor sem entrada ainda não foi liberado.
	Allocations map[string]int
	// AllocationsSet false: escola ainda na regra da cota automática; a
	// primeira leitura grava a cota de hoje como liberação (MigrateAllocations).
	AllocationsSet bool
	// AllocRev conta as gravações das liberações: quem grava confere que
	// ninguém mudou desde a leitura, para a soma nunca passar do saldo.
	AllocRev int

	// Regra antiga, só para a migração: limites menores e quem dividia a franquia.
	Overrides  map[string]CapOverride
	Members    map[string]bool
	MembersSet bool
	// Extras da regra antiga, ainda valendo no mês em que foram dados.
	Extras map[string]Extra

	// Transfers é o saldo líquido das transferências entre professores, por
	// período (AAAA-MM) e professor: positivo recebeu, negativo enviou. Vale
	// só no mês em que foi feita; a liberação mensal não muda.
	Transfers map[string]map[string]int
	UpdatedBy string
	UpdatedAt time.Time
}

// Moved devolve o saldo das transferências do professor no período.
func (c TeacherCaps) Moved(userID, period string) int {
	return c.Transfers[period][userID]
}

// Transfer é a coordenação passando créditos que um professor não vai usar
// para outro, no mês corrente. Não mexe na franquia da escola nem na
// liberação mensal: baixa o teto do mês de quem envia e sobe o de quem recebe.
type Transfer struct {
	Period  string
	From    string
	To      string
	Credits int
	By      string
	At      time.Time
}

// inSplit diz se o professor dividia a franquia na regra antiga.
func (c TeacherCaps) inSplit(userID string) bool {
	return !c.MembersSet || c.Members[userID]
}

// MigrateAllocations converte a regra antiga em liberações: quem dividia a
// franquia recebe a cota de hoje (ou o limite menor, se havia), quem estava
// aguardando fica sem liberação. Ninguém ganha nem perde crédito na troca.
func (c TeacherCaps) MigrateAllocations(monthly int, activeIDs []string) map[string]int {
	n := 0
	for _, id := range activeIDs {
		if c.inSplit(id) {
			n++
		}
	}
	quota := Quota(monthly, n)
	out := map[string]int{}
	for _, id := range activeIDs {
		if !c.inSplit(id) {
			continue
		}
		v := quota
		if o, ok := c.Overrides[id]; ok && o.Value < quota {
			v = o.Value
		}
		out[id] = v
	}
	return out
}

// Stale devolve, em ordem, os professores com liberação gravada que não estão
// mais entre os ativos (desativados, excluídos ou que deixaram de ser
// professor). A liberação deles não conta no saldo (Allocated) e deve ser
// apagada: reativado, o professor volta a aguardar liberação.
func (c TeacherCaps) Stale(activeIDs []string) []string {
	active := make(map[string]bool, len(activeIDs))
	for _, id := range activeIDs {
		active[id] = true
	}
	out := []string{}
	for id := range c.Allocations {
		if !active[id] {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// Allocated soma o que está liberado por mês para os professores ativos.
func (c TeacherCaps) Allocated(activeIDs []string) int {
	n := 0
	for _, id := range activeIDs {
		n += c.Allocations[id]
	}
	return n
}

// Situação da liberação de um professor.
const (
	CapSourceReleased = "liberado"   // a coordenação liberou um valor por mês
	CapSourcePending  = "aguardando" // professor novo: sem crédito até a coordenação liberar
)

// TeacherCap é o teto efetivo de um professor no mês.
type TeacherCap struct {
	// Base é a liberação mensal do professor.
	Base   int
	Source string
	// Moved é o saldo das transferências do mês: soma (recebeu) ou tira
	// (enviou) da liberação.
	Moved int
	// Extra é o crédito extra da regra antiga ainda valendo neste mês.
	Extra int
}

// Franchise é o que o professor gasta da franquia no mês: liberação mais
// transferências, nunca negativo (a liberação pode cair depois de enviar).
func (t TeacherCap) Franchise() int { return max(t.Base+t.Moved, 0) }

// Total é o teto do mês: liberação, transferências e extra antigo.
func (t TeacherCap) Total() int { return t.Franchise() + t.Extra }

// For devolve o teto do professor no período.
func (c TeacherCaps) For(userID, period string) TeacherCap {
	tc := TeacherCap{Source: CapSourcePending}
	if v, ok := c.Allocations[userID]; ok {
		tc.Base, tc.Source = v, CapSourceReleased
	}
	if e, ok := c.Extras[userID]; ok && e.Period == period {
		tc.Extra = e.Credits
	}
	tc.Moved = c.Moved(userID, period)
	return tc
}

// ValidCap confere um valor liberado pela coordenação.
func ValidCap(v int) error {
	if v < 0 || v > MaxTeacherCap {
		return lessonplan.Invalid("o valor deve ficar entre 0 e 100.000 créditos",
			lessonplan.FieldError{Field: "cap", Reason: "out_of_range"})
	}
	return nil
}
