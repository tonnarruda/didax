package ports

import (
	"context"
	"errors"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
)

// ErrCreditEntryExists é devolvido por InsertCreditEntry quando a linha com o
// mesmo ID (chave de idempotência) já está no extrato.
var ErrCreditEntryExists = errors.New("ports: linha do extrato já existe")

// ErrCreditWeightsExists é devolvido por InsertCreditWeights quando a versão
// já foi gravada (dois operadores salvando ao mesmo tempo).
var ErrCreditWeightsExists = errors.New("ports: versão da tabela de pesos já existe")

// CreditWeightsStore guarda as versões da tabela de pesos (SPEC-018 CR-21).
// Só inclusão: uma versão gravada nunca muda.
type CreditWeightsStore interface {
	// LatestCreditWeights devolve a versão mais recente; nil sem nenhuma gravada.
	LatestCreditWeights(ctx context.Context) (*credits.WeightTable, error)
	// ListCreditWeights devolve as últimas limit versões, a mais recente primeiro.
	ListCreditWeights(ctx context.Context, limit int) ([]credits.WeightTable, error)
	// InsertCreditWeights grava uma versão; ErrCreditWeightsExists se ela já existir.
	InsertCreditWeights(ctx context.Context, t credits.WeightTable) error
}

// CreditStore persiste franquias, pacotes e o extrato de créditos (SPEC-018).
// Débitos são atômicos por documento, sem transação: o serviço desfaz o
// débito quando a linha do extrato não pode ser gravada.
type CreditStore interface {
	// SyncCreditPeriod cria o período se não existir e grava allowance (a
	// franquia mensal atual da escola) num único update; Used é preservado.
	SyncCreditPeriod(ctx context.Context, tenantID, period string, allowance int, at time.Time) (credits.PeriodState, error)
	// DebitAllowance soma amount a Used se Used + amount <= Allowance. ok é
	// false quando o saldo não cobre a ação inteira; o período precisa existir.
	DebitAllowance(ctx context.Context, tenantID, period string, amount int) (ok bool, err error)
	// CreditAllowance desconta amount de Used (devolução ou desfazer débito).
	CreditAllowance(ctx context.Context, tenantID, period string, amount int) error
	// AddBlockUses soma delta (negativo para devolver) aos usos do professor
	// no mês numa funcionalidade cobrada por bloco e devolve o total depois
	// da soma. Atômico: duas requisições ao mesmo tempo nunca leem o mesmo total.
	AddBlockUses(ctx context.Context, tenantID, period, userID string, feature usage.Feature, delta int) (after int, err error)

	InsertCreditGrant(ctx context.Context, g credits.Grant) error
	// ListCreditGrants devolve os pacotes da escola, o que vence primeiro antes.
	ListCreditGrants(ctx context.Context, tenantID string) ([]credits.Grant, error)
	// DebitGrant desconta amount do pacote se ele vale em now e tem saldo para
	// a ação inteira. ok é false caso contrário.
	DebitGrant(ctx context.Context, tenantID, grantID string, amount int, now time.Time) (ok bool, err error)
	// CreditGrant devolve amount ao pacote.
	CreditGrant(ctx context.Context, tenantID, grantID string, amount int) error
	// AdjustCreditGrant tira amount do pacote se ele tiver esse saldo, vencido
	// ou não (CR-10: o pacote nunca fica negativo).
	AdjustCreditGrant(ctx context.Context, tenantID, grantID string, amount int) (ok bool, err error)

	// InsertCreditEntry grava uma linha no extrato. Devolve
	// ErrCreditEntryExists se o ID já existir.
	InsertCreditEntry(ctx context.Context, e credits.Entry) error
	// FindCreditEntry busca a linha pelo ID; NotFound se não existir.
	FindCreditEntry(ctx context.Context, tenantID, id string) (*credits.Entry, error)
	// ListCreditEntries devolve o extrato da escola, mais recente primeiro.
	ListCreditEntries(ctx context.Context, tenantID string, limit int) ([]credits.Entry, error)
	// ListCreditEntriesInPeriod devolve todas as linhas da escola num período.
	ListCreditEntriesInPeriod(ctx context.Context, tenantID, period string) ([]credits.Entry, error)
	// ListCreditEntriesSince devolve as linhas de todas as escolas a partir do
	// período fromPeriod (inclusive), para o relatório de calibração (CR-15).
	ListCreditEntriesSince(ctx context.Context, fromPeriod string) ([]credits.Entry, error)
	// ListCreditPeriods devolve a franquia e o uso de todas as escolas num mês
	// (só as que já tiveram o período criado).
	ListCreditPeriods(ctx context.Context, period string) ([]credits.PeriodState, error)
}

// Tipos de lançamento no saldo da Anthropic.
const (
	// TopupPurchase é crédito comprado: soma ao saldo.
	TopupPurchase = ""
	// TopupBalanceCheck é o saldo lido no Console da Anthropic num instante:
	// substitui o saldo calculado a partir dali (a Anthropic não tem API de saldo).
	TopupBalanceCheck = "conferencia"
)

// AnthropicTopup é um lançamento no saldo pré-pago da Anthropic, informado à
// mão pelo operador (CR-14): um aporte ou uma conferência do saldo.
type AnthropicTopup struct {
	ID             string
	Kind           string // TopupPurchase ou TopupBalanceCheck
	AmountMicroUSD int64  // valor do aporte, ou saldo lido no Console
	At             time.Time
	Note           string
	OperatorID     string
}

// AnthropicTopups persiste os aportes na Anthropic.
type AnthropicTopups interface {
	InsertAnthropicTopup(ctx context.Context, t AnthropicTopup) error
	// ListAnthropicTopups devolve os aportes, o mais antigo primeiro.
	ListAnthropicTopups(ctx context.Context) ([]AnthropicTopup, error)
}

// TeacherCapStore guarda os créditos liberados por professor e o uso de cada um no mês (CR-18).
type TeacherCapStore interface {
	// TeacherCaps devolve as liberações da escola (vazio se nunca configuradas).
	TeacherCaps(ctx context.Context, tenantID string) (credits.TeacherCaps, error)
	// InitTeacherAllocations grava as liberações convertidas da regra antiga,
	// só se a escola ainda não tem liberações. Chamada concorrente não
	// sobrescreve.
	InitTeacherAllocations(ctx context.Context, tenantID string, alloc map[string]int) error
	// SetTeacherAllocations grava a liberação mensal de cada professor de
	// alloc, num único update, só se as liberações ainda estão na revisão
	// rev (quem leu e validou a soma viu o mesmo estado); senão ok é false.
	SetTeacherAllocations(ctx context.Context, tenantID string, alloc map[string]int, rev int, by string, at time.Time) (ok bool, err error)
	// ClearTeacherAllocations apaga a liberação mensal dos professores de
	// userIDs, num único update, só se as liberações ainda estão na revisão
	// rev; senão ok é false e nada muda.
	ClearTeacherAllocations(ctx context.Context, tenantID string, userIDs []string, rev int, by string, at time.Time) (ok bool, err error)
	// TransferTeacherCredits tira t.Credits do saldo de transferências de
	// t.From e soma ao de t.To no período, e registra a transferência, num
	// único update. Só aplica se o saldo de t.From ainda for fromMoved (quem
	// leu e validou viu o mesmo estado); senão ok é false e nada muda.
	TransferTeacherCredits(ctx context.Context, tenantID string, t credits.Transfer, fromMoved int) (ok bool, err error)
	// TeacherTransfers devolve as últimas limit transferências da escola, a
	// mais recente primeiro.
	TeacherTransfers(ctx context.Context, tenantID string, limit int) ([]credits.Transfer, error)
	// DebitUserPeriod soma amount ao uso do professor no mês se cap for nil ou
	// a ação inteira couber em cap (uso + amount <= cap), num único update. ok
	// é false quando não cabe; used é o uso do mês depois do débito.
	DebitUserPeriod(ctx context.Context, tenantID, period, userID string, amount int, cap *int) (ok bool, used int, err error)
	// CreditUserPeriod desconta amount do uso do professor no mês.
	CreditUserPeriod(ctx context.Context, tenantID, period, userID string, amount int) error
	// UserPeriodUsed devolve o uso do professor no mês.
	UserPeriodUsed(ctx context.Context, tenantID, period, userID string) (int, error)
}

// TeacherDirectory lista os professores ativos de uma escola (CR-04).
type TeacherDirectory interface {
	ActiveTeacherIDs(ctx context.Context, tenantID string) ([]string, error)
}
