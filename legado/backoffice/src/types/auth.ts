/** Perfis de acesso (DIDAX-BACKOFFICE-001 §3.7). Espelham operator.Role no backend. */
export type Role = 'super_admin' | 'operacional' | 'financeiro'

/** Áreas do backoffice. Espelham operator.Permission no backend. */
export type Permission =
  | 'dashboard'
  | 'operacao'
  | 'comercial'
  | 'financeiro'
  | 'ia_config'
  | 'suporte'
  | 'administracao'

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
}
