import type { Operator, Permission, Role } from '@/types/auth'

/**
 * Matriz §3.2, só para montar a tela e os testes. Quem decide é o backend
 * (403 + auditoria); a fonte em produção é `permissions` do /auth/me.
 */
const ALL: Permission[] = [
  'dashboard', 'organizacoes.ler', 'organizacoes.editar', 'usuarios.ler', 'usuarios.editar',
  'contratos.ler', 'contratos.editar', 'financeiro.ler', 'financeiro.editar',
  'ia_consumo.ler', 'ia_consumo.editar', 'ia_provedores.ler', 'ia_provedores.editar',
  'suporte.ler', 'suporte.editar', 'analytics.ler', 'monitoramento.ler', 'auditoria.ler',
  'pedagogico.ler', 'pedagogico.editar', 'administradores', 'configuracoes.ler', 'configuracoes.tecnicas', 'configuracoes.editar',
]

export const ROLE_MATRIX: Record<Role, Permission[]> = {
  super_admin: ALL,
  operacional: [
    'dashboard', 'organizacoes.ler', 'organizacoes.editar', 'usuarios.ler', 'usuarios.editar',
    'contratos.ler', 'financeiro.ler', 'ia_consumo.ler', 'ia_provedores.ler',
    'suporte.ler', 'suporte.editar', 'analytics.ler', 'monitoramento.ler', 'auditoria.ler',
    'pedagogico.ler', 'pedagogico.editar',
  ],
  financeiro: [
    'dashboard', 'organizacoes.ler', 'usuarios.ler', 'contratos.ler', 'contratos.editar',
    'financeiro.ler', 'financeiro.editar', 'ia_consumo.ler', 'ia_provedores.ler',
    'suporte.ler', 'analytics.ler', 'auditoria.ler', 'pedagogico.ler',
  ],
  tecnico: [
    'dashboard', 'organizacoes.ler', 'usuarios.ler', 'contratos.ler', 'financeiro.ler',
    'ia_consumo.ler', 'ia_consumo.editar', 'ia_provedores.ler', 'ia_provedores.editar',
    'suporte.ler', 'analytics.ler', 'monitoramento.ler', 'auditoria.ler',
    'pedagogico.ler', 'configuracoes.ler', 'configuracoes.tecnicas',
  ],
}

export function can(op: Operator | null | undefined, perm: Permission): boolean {
  return !!op?.permissions?.includes(perm)
}

export function canAny(op: Operator | null | undefined, perms: Permission[]): boolean {
  return perms.some((p) => can(op, p))
}
