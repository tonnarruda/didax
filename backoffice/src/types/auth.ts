/** Perfis (DIDAX-BACKOFFICE2.0 §3.1). Espelham operator.Role no backend. */
export type Role = 'super_admin' | 'operacional' | 'financeiro' | 'tecnico'

/** Área + nível (DIDAX-BACKOFFICE-003 D-02). Espelham operator.Permission. */
export type Permission =
  | 'dashboard'
  | 'organizacoes.ler'
  | 'organizacoes.editar'
  | 'usuarios.ler'
  | 'usuarios.editar'
  | 'contratos.ler'
  | 'contratos.editar'
  | 'financeiro.ler'
  | 'financeiro.editar'
  | 'ia_consumo.ler'
  | 'ia_consumo.editar'
  | 'ia_provedores.ler'
  | 'ia_provedores.editar'
  | 'suporte.ler'
  | 'suporte.editar'
  | 'analytics.ler'
  | 'monitoramento.ler'
  | 'auditoria.ler'
  | 'pedagogico.ler'
  | 'pedagogico.editar'
  | 'administradores'
  | 'configuracoes.ler'
  | 'configuracoes.tecnicas'
  | 'configuracoes.editar'

export interface Operator {
  id: string
  email: string
  name: string
  role: Role
  permissions: Permission[]
}

export interface Session {
  token: string
  expiresAt: string
  issuedAt: number
  operator: Operator
}

export const ROLE_LABELS: Record<Role, string> = {
  super_admin: 'Super Admin',
  operacional: 'Admin Operacional',
  financeiro: 'Admin Financeiro',
  tecnico: 'Admin Técnico',
}
