import type { Operator, Permission, Role } from '@/types/auth'

/**
 * Matriz de perfis (§3.7), só para montar a tela. Quem decide é o backend:
 * esconder um item de menu não é controle de segurança. A fonte é a lista
 * `permissions` que o servidor devolve no login e em /auth/me.
 */
export const ROLE_MATRIX: Record<Role, Permission[]> = {
  super_admin: ['dashboard', 'operacao', 'comercial', 'financeiro', 'ia_config', 'suporte', 'administracao'],
  operacional: ['dashboard', 'operacao', 'suporte'],
  financeiro: ['dashboard', 'comercial', 'financeiro'],
}

export const PERMISSION_LABELS: Record<Permission, string> = {
  dashboard: 'Dashboard',
  operacao: 'Operação (escolas, usuários, atividade)',
  comercial: 'Comercial (contratos, planos e preços)',
  financeiro: 'Financeiro e custos',
  ia_config: 'Configuração de IA e credenciais',
  suporte: 'Suporte e diagnóstico',
  administracao: 'Administradores e auditoria',
}

export function can(op: Operator | null | undefined, perm: Permission): boolean {
  return !!op?.permissions?.includes(perm)
}

export function canAny(op: Operator | null | undefined, perms: Permission[]): boolean {
  return perms.some((p) => can(op, p))
}
