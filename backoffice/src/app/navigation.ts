import type { Permission } from '@/types/auth'

/** Menu principal (DIDAX-BACKOFFICE2.0 §4.1). Cada item exige uma permissão. */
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
  {
    label: 'Operação',
    items: [
      { label: 'Dashboard', to: '/', permission: 'dashboard' },
      { label: 'Organizações', to: '/organizacoes', permission: 'organizacoes.ler' },
      { label: 'Escolas e unidades', to: '/escolas', permission: 'organizacoes.ler' },
      { label: 'Usuários', to: '/usuarios', permission: 'usuarios.ler' },
      { label: 'Suporte', to: '/suporte', permission: 'suporte.ler' },
      { label: 'Pré-requisitos BNCC', to: '/pre-requisitos', permission: 'pedagogico.ler' },
    ],
  },
  {
    label: 'Negócio',
    items: [
      { label: 'Planos e contratos', to: '/contratos', permission: 'contratos.ler' },
      { label: 'Financeiro', to: '/financeiro', permission: 'financeiro.ler' },
      { label: 'Analytics', to: '/analytics', permission: 'analytics.ler' },
    ],
  },
  {
    label: 'Tecnologia',
    items: [
      { label: 'IA e consumo', to: '/ia', permission: 'ia_consumo.ler' },
      { label: 'Provedores e modelos', to: '/provedores', permission: 'ia_provedores.ler' },
      { label: 'Monitoramento', to: '/monitoramento', permission: 'monitoramento.ler' },
      { label: 'Auditoria e segurança', to: '/auditoria', permission: 'auditoria.ler' },
      { label: 'Configurações', to: '/configuracoes', permission: 'configuracoes.ler' },
    ],
  },
]

/** Item ativo: o de prefixo mais longo que casa com o caminho. */
export function activeItem(pathname: string, groups: NavGroup[]): NavItem | undefined {
  let best: NavItem | undefined
  for (const g of groups) {
    for (const i of g.items) {
      const hit = i.to === '/' ? pathname === '/' : pathname === i.to || pathname.startsWith(i.to + '/')
      if (hit && (!best || i.to.length > best.to.length)) best = i
    }
  }
  return best
}
