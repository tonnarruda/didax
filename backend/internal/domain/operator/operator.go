// Package operator descreve a conta de operador Didax (backoffice, SPEC-016).
// Operador não é usuário de escola: não tem tenant nem papel do app.
package operator

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status da conta.
type Status string

const (
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

// Operator é uma pessoa da Didax com acesso ao backoffice.
type Operator struct {
	ID           string
	Email        string
	Name         string
	PasswordHash string
	Status       Status
	// Role é o perfil de acesso (DIDAX-BACKOFFICE-001 §3.7). Vazio em contas
	// antigas: ver EffectiveRole.
	Role        Role
	CreatedAt   time.Time
	LastLoginAt *time.Time
}

// NormalizeEmail normaliza o e-mail do operador.
func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// Validate verifica o cadastro.
func (o Operator) Validate() error {
	if strings.TrimSpace(o.ID) == "" {
		return lessonplan.Invalid("operador inválido", lessonplan.FieldError{Field: "id", Reason: "required"})
	}
	if e := NormalizeEmail(o.Email); e == "" || !strings.Contains(e, "@") {
		return lessonplan.Invalid("e-mail do operador inválido", lessonplan.FieldError{Field: "email", Reason: "invalid"})
	}
	name := strings.TrimSpace(o.Name)
	if name == "" || utf8.RuneCountInString(name) > 120 {
		return lessonplan.Invalid("nome do operador inválido", lessonplan.FieldError{Field: "name", Reason: "invalid"})
	}
	if o.Status != StatusActive && o.Status != StatusDisabled {
		return lessonplan.Invalid("status do operador inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	if o.Role != "" && !o.Role.Valid() {
		return lessonplan.Invalid("perfil de operador inválido", lessonplan.FieldError{Field: "role", Reason: "invalid"})
	}
	return nil
}

// Active indica se o operador pode entrar.
func (o Operator) Active() bool { return o.Status == StatusActive }

// AuditEntry é uma ação do operador, gravada sem alteração posterior.
type AuditEntry struct {
	ID            string
	At            time.Time
	OperatorID    string
	OperatorEmail string
	Action        string
	SchoolID      string
	Target        string
	Detail        string
	// Origin é o IP de onde veio a ação, quando disponível (§3.7).
	Origin string
	// Result é o resultado da operação; vazio vale "sucesso" (§3.7).
	Result string
}

// Ações auditadas.
const (
	ActionLogin          = "login"
	ActionSchoolCreate   = "escola.criar"
	ActionSchoolUpdate   = "escola.editar"
	ActionSchoolSuspend  = "escola.suspender"
	ActionSchoolActivate = "escola.reativar"
	ActionImport         = "importacao"
	ActionInvite         = "convite.emitir"
	ActionUserAdd        = "usuario.adicionar"
	ActionUserDisable    = "usuario.desativar"
	ActionUserEnable     = "usuario.reativar"
	// Uso do app com um papel da escola (admin.didaxedu.app): a entrada e cada
	// alteração feita com ele.
	ActionViewAs = "usuario.ver_como"
	ActionActAs  = "usuario.alterar_como"
	// Saldo pré-pago na Anthropic e uso justo de IA.
	ActionAnthropicTopup = "anthropic.aporte"
	ActionAnthropicCheck = "anthropic.conferencia"
	ActionFairUseLimit   = "uso_justo.limite"
	// ActionAIReserve: parâmetros da reserva de IA na Anthropic por escola.
	ActionAIReserve = "ia.reserva"
	// ActionAIBudget e ActionAIBudgetExtra: franquia mensal de IA da escola e
	// valor extra liberado no mês (DIDAX-COM-003 §6).
	ActionAIBudget      = "ia.franquia"
	ActionAIBudgetExtra = "ia.franquia_extra"
	// Pacotes de correções do Letramento (DIDAX-COM-002).
	ActionLiteracyPackOffer = "letramento.pacote_catalogo"
	ActionLiteracyPackGrant = "letramento.pacote_lancar"
	// Módulos por escola (SPEC-022).
	ActionModulesSet     = "modulos.alterar"
	ActionModulesMigrate = "modulos.migrar"
	ActionTeacherLimit   = "professores.limite"
	// Propostas comerciais.
	ActionPriceTable     = "propostas.precos"
	ActionProposalCreate = "proposta.criar"
	ActionProposalUpdate = "proposta.editar"
	ActionProposalStatus = "proposta.situacao"
	ActionProposalDelete = "proposta.excluir"
	// Contrato e billing (SPEC-024).
	ActionContractCreate = "contrato.criar"
	ActionContractUpdate = "contrato.editar"
	ActionContractApply  = "contrato.aplicar"
	// Ações da SPEC-024 que não são mais gravadas: ficam para o histórico.
	ActionChargePaid   = "cobranca.paga"
	ActionChargeUnpaid = "cobranca.desfazer"
	// Mensalidades e contrato (SPEC-026).
	ActionPayment        = "mensalidade.pagamento"
	ActionPaymentReverse = "mensalidade.pagamento_estorno"
	ActionAdjustment     = "mensalidade.ajuste"
	ActionAdjustReverse  = "mensalidade.ajuste_estorno"
	ActionContractEnd    = "contrato.encerrar"
	ActionContractRenew  = "contrato.renovar"
	// Letramento por professor.
	ActionFluencyLimit    = "letramento.limite"
	ActionFluencyTeachers = "letramento.professores"
	// ActionLiteracyWriting: liga ou desliga o Letramento da escola (SPEC-023 D-07, D-14).
	ActionLiteracyWriting = "letramento.producao_textual"
	// Administradores (DIDAX-BACKOFFICE-001 §3.7).
	ActionOperatorCreate  = "administrador.criar"
	ActionOperatorDisable = "administrador.desativar"
	ActionOperatorEnable  = "administrador.reativar"
	ActionOperatorRole    = "administrador.perfil"
	// Configuração de IA (DIDAX-RF-001).
	ActionAIRoutes   = "ia.rotas"
	ActionModelPrice = "ia.preco"
	// ActionFXRate: cotação de câmbio cadastrada (§3.6).
	ActionFXRate = "cambio.cadastrar"
	// ActionSkillLink: pré-requisito entre habilidades criado ou revisado (Radar).
	ActionSkillLink = "pedagogico.prerequisito"
	// ActionAccessDenied: tentativa de rota sem permissão (§6, §9 fluxo 9).
	ActionAccessDenied = "acesso.negado"
)

// Resultados da auditoria.
const (
	ResultSuccess = "sucesso"
	ResultDenied  = "negado"
)
