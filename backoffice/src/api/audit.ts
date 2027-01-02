import { http } from '@/services/http'
import type { ItemList } from '@/types/api'

export interface AuditItem {
  at: string
  operator_email: string
  action: string
  school_id?: string
  target?: string
  detail?: string
  origin?: string
  result: 'sucesso' | 'negado' | string
}

export interface AuditQuery {
  school_id?: string
  operator_id?: string
  action?: string
  /** Prefixo do recurso: "organizacao.", "contrato."… */
  resource?: string
  target?: string
  from?: string
  to?: string
  limit?: number
}

export const auditApi = {
  list: (q: AuditQuery = {}) => http.get<ItemList<AuditItem>>('/audit', { ...q }),
}

/** Recursos auditados (prefixo da ação) para o filtro. */
export const AUDIT_RESOURCES: { value: string; label: string }[] = [
  { value: 'login', label: 'Acesso (login)' },
  { value: 'acesso.', label: 'Acessos negados' },
  { value: 'organizacao.', label: 'Organizações' },
  { value: 'escola.', label: 'Escolas' },
  { value: 'usuario.', label: 'Usuários' },
  { value: 'convite.', label: 'Convites' },
  { value: 'administrador.', label: 'Administradores e permissões' },
  { value: 'contrato.', label: 'Contratos' },
  { value: 'plano.', label: 'Planos e preços' },
  { value: 'proposta', label: 'Propostas' },
  { value: 'mensalidade.', label: 'Cobranças e pagamentos' },
  { value: 'ia.', label: 'IA: limites, rotas e preços' },
  { value: 'letramento.', label: 'Letramento' },
  { value: 'anthropic.', label: 'Saldo no provedor de IA' },
  { value: 'cambio.', label: 'Câmbio' },
  { value: 'modulos.', label: 'Módulos' },
  { value: 'chamado.', label: 'Chamados' },
  { value: 'configuracao.', label: 'Configurações globais' },
  { value: 'pedagogico.', label: 'Pré-requisitos BNCC' },
  { value: 'feature_flag.', label: 'Feature flags' },
]
