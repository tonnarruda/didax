import type { Role } from '@/types/auth'

/** Situação da conta do administrador (operator.Status no backend). */
export type OperatorStatus = 'active' | 'disabled'

/** Administrador como GET /operators devolve (backoffice_admin.go). */
export interface AdminOperator {
  id: string
  email: string
  name: string
  role: Role
  status: OperatorStatus
  created_at: string
  last_login_at: string | null
}

export interface CreateOperatorInput {
  email: string
  name: string
  role: Role
}

/** Resposta do POST /operators: a senha temporária vem só aqui, uma vez. */
export interface CreateOperatorResult {
  operator: AdminOperator
  temporary_password: string
}

/** Resultado registrado na auditoria (operator.ResultSuccess/ResultDenied). */
export type AuditResult = 'sucesso' | 'negado' | string

/** Registro de auditoria (auditResponse em backoffice.go). */
export interface AuditEntry {
  at: string
  operator_email: string
  action: string
  school_id?: string
  target?: string
  detail?: string
  origin?: string
  result: AuditResult
}

export interface AuditFilters {
  operator_id?: string
  action?: string
  school_id?: string
  limit?: number
}

/** GET /fair-use: só o que a tela de configurações usa. */
export interface FairUseSettings {
  period: string
  threshold_micro_usd: number
}

export const STATUS_LABELS: Record<OperatorStatus, string> = {
  active: 'Ativo',
  disabled: 'Desativado',
}

export const RESULT_LABELS: Record<string, string> = {
  sucesso: 'Sucesso',
  negado: 'Negado',
}

/**
 * Ações auditadas (constantes em backend/internal/domain/operator/operator.go).
 * Ação desconhecida aparece pelo código.
 */
export const ACTION_LABELS: Record<string, string> = {
  login: 'Entrou no backoffice',
  'escola.criar': 'Criou escola',
  'escola.editar': 'Editou dados da escola',
  'escola.suspender': 'Desativou escola',
  'escola.reativar': 'Reativou escola',
  importacao: 'Importou usuários e turmas',
  'convite.emitir': 'Gerou convite',
  'usuario.adicionar': 'Adicionou usuário',
  'usuario.desativar': 'Desativou usuário',
  'usuario.reativar': 'Reativou usuário',
  'creditos.configurar': 'Configurou créditos de IA',
  'creditos.liberar': 'Liberou créditos de IA',
  'creditos.ajustar': 'Ajustou créditos de IA',
  'anthropic.aporte': 'Registrou aporte na Anthropic',
  'anthropic.conferencia': 'Conferiu o saldo da Anthropic',
  'creditos.pesos': 'Mudou os pesos de créditos de IA',
  'uso_justo.limite': 'Mudou o limite de uso justo de IA',
  'modulos.alterar': 'Mudou os módulos da escola',
  'modulos.migrar': 'Ligou os módulos na migração',
  'professores.limite': 'Mudou o limite de professores',
  'propostas.precos': 'Mudou a tabela de preços',
  'proposta.criar': 'Criou proposta comercial',
  'proposta.editar': 'Editou proposta comercial',
  'proposta.situacao': 'Mudou a situação de proposta',
  'proposta.excluir': 'Excluiu proposta comercial',
  'contrato.criar': 'Criou contrato',
  'contrato.editar': 'Editou contrato',
  'contrato.aplicar': 'Aplicou contrato',
  'contrato.encerrar': 'Encerrou contrato',
  'contrato.renovar': 'Renovou contrato',
  'cobranca.paga': 'Marcou cobrança como paga',
  'cobranca.desfazer': 'Desfez pagamento de cobrança',
  'mensalidade.pagamento': 'Registrou pagamento de mensalidade',
  'mensalidade.pagamento_estorno': 'Estornou pagamento de mensalidade',
  'mensalidade.ajuste': 'Ajustou mensalidade',
  'mensalidade.ajuste_estorno': 'Estornou ajuste de mensalidade',
  'letramento.limite': 'Mudou quantos professores têm Letramento',
  'letramento.professores': 'Escolheu os professores com Letramento',
  'letramento.producao_textual': 'Ligou ou desligou o Letramento da escola',
  'administrador.criar': 'Cadastrou administrador',
  'administrador.desativar': 'Desativou administrador',
  'administrador.reativar': 'Reativou administrador',
  'administrador.perfil': 'Trocou o perfil de administrador',
  'acesso.negado': 'Tentou acessar área sem permissão',
  // Câmbio e configuração de IA (DIDAX-BACKOFFICE-001 §3.6, DIDAX-RF-001).
  'cambio.cadastrar': 'Cadastrou cotação de câmbio',
  'ia.rotas': 'Mudou provedor/modelo das funcionalidades de IA',
  'ia.preco': 'Cadastrou preço de modelo de IA',
}

export const actionLabel = (a: string) => ACTION_LABELS[a] ?? a
