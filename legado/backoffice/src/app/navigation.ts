import type { Permission } from '@/types/auth'

/**
 * Arquitetura de navegação (DIDAX-BACKOFFICE-001 §2). Cada item exige uma
 * permissão; o menu esconde o que o perfil não acessa, e o backend recusa
 * do mesmo jeito.
 */
export interface NavItem {
  label: string
  to: string
  permission: Permission
}

export interface NavGroup {
  label: string
  items: NavItem[]
}

export const NAVIGATION: NavGroup[] = [
  { label: 'Dashboard', items: [{ label: 'Dashboard', to: '/', permission: 'dashboard' }] },
  {
    label: 'Operação',
    items: [
      { label: 'Escolas', to: '/escolas', permission: 'operacao' },
      { label: 'Usuários', to: '/usuarios', permission: 'operacao' },
      { label: 'Atividade da plataforma', to: '/atividade', permission: 'operacao' },
    ],
  },
  {
    label: 'Comercial',
    items: [
      { label: 'Contratos', to: '/comercial/contratos', permission: 'comercial' },
      { label: 'Planos e preços', to: '/comercial/planos', permission: 'comercial' },
    ],
  },
  {
    label: 'Inteligência Artificial',
    items: [
      { label: 'Provedores', to: '/ia/provedores', permission: 'ia_config' },
      { label: 'Modelos', to: '/ia/modelos', permission: 'ia_config' },
      { label: 'Preços dos modelos', to: '/ia/precos', permission: 'ia_config' },
      { label: 'Configuração de funcionalidades', to: '/ia/funcionalidades', permission: 'ia_config' },
    ],
  },
  {
    label: 'Financeiro e Custos',
    items: [
      { label: 'Visão geral', to: '/financeiro', permission: 'financeiro' },
      { label: 'Câmbio', to: '/financeiro/cambio', permission: 'financeiro' },
      { label: 'Consumo de IA', to: '/financeiro/consumo', permission: 'financeiro' },
      { label: 'Custos por funcionalidade', to: '/financeiro/funcionalidades', permission: 'financeiro' },
      { label: 'Custos por escola', to: '/financeiro/escolas', permission: 'financeiro' },
      { label: 'Rentabilidade', to: '/financeiro/rentabilidade', permission: 'financeiro' },
    ],
  },
  {
    label: 'Administração',
    items: [
      { label: 'Administradores', to: '/admin/administradores', permission: 'administracao' },
      { label: 'Permissões', to: '/admin/permissoes', permission: 'administracao' },
      { label: 'Auditoria', to: '/admin/auditoria', permission: 'administracao' },
      { label: 'Configurações', to: '/admin/configuracoes', permission: 'administracao' },
    ],
  },
  {
    label: 'Suporte e Diagnóstico',
    items: [
      { label: 'Erros', to: '/suporte/erros', permission: 'suporte' },
      { label: 'Integrações', to: '/suporte/integracoes', permission: 'suporte' },
      { label: 'Saúde dos serviços', to: '/suporte/saude', permission: 'suporte' },
    ],
  },
]

/** Item que corresponde ao caminho: o de prefixo mais longo ("/" só exato). */
export function matchItem(path: string, items: NavItem[]): NavItem | undefined {
  let best: NavItem | undefined
  for (const i of items) {
    const hit = i.to === '/' ? path === '/' : path === i.to || path.startsWith(i.to + '/')
    if (hit && (!best || i.to.length > best.to.length)) best = i
  }
  return best
}

/** Grupo da página aberta. */
export function activeGroup(path: string, groups: NavGroup[]): NavGroup | undefined {
  let best: { g: NavGroup; len: number } | undefined
  for (const g of groups) {
    const i = matchItem(path, g.items)
    if (i && (!best || i.to.length > best.len)) best = { g, len: i.to.length }
  }
  return best?.g
}
