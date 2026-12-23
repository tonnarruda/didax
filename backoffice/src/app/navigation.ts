/**
 * Menu principal: as três áreas do backoffice. Uma área pode ter abas; a
 * que ainda não tem abre uma página única.
 */
export interface Tab {
  label: string
  /** Caminho relativo ao nível de cima (ex.: "contratos"); "" é a sub-aba inicial. */
  path: string
  description: string
  /** Sub-abas, no máximo um nível. */
  tabs?: Tab[]
}

export interface Area {
  label: string
  to: string
  description: string
  tabs?: Tab[]
}

export const AREAS: Area[] = [
  { label: 'Operação', to: '/operacao', description: 'Escolas, pessoas e o dia a dia da plataforma.' },
  {
    label: 'Negócio',
    to: '/negocio',
    description: 'Planos, contratos e receita.',
    tabs: [
      {
        label: 'Contratos',
        path: 'contratos',
        description: 'Contratos das escolas e propostas comerciais.',
        tabs: [
          { label: 'Contratos das escolas', path: '', description: 'Contratos das escolas.' },
          { label: 'Propostas', path: 'propostas', description: 'Propostas comerciais enviadas às escolas.' },
        ],
      },
      { label: 'Financeiro', path: 'financeiro', description: 'Faturamento, recebimentos e custos.' },
      { label: 'Planos', path: 'planos', description: 'Planos e recursos à venda.' },
      { label: 'Analytics', path: 'analytics', description: 'Uso e saúde das escolas.' },
    ],
  },
  { label: 'Tecnologia', to: '/tecnologia', description: 'IA, provedores e saúde do sistema.' },
]

/** Área ativa: a que casa com o início do caminho. */
export function activeArea(pathname: string): Area | undefined {
  return AREAS.find((a) => pathname === a.to || pathname.startsWith(a.to + '/'))
}

/** Aba ativa da área: o primeiro segmento depois do caminho da área. */
export function activeTab(area: Area, pathname: string): Tab | undefined {
  const seg = pathname.slice(area.to.length + 1).split('/')[0]
  return area.tabs?.find((t) => t.path === seg)
}

/** Sub-aba ativa: a do segmento seguinte, ou a inicial ("") sem segmento. */
export function activeSubTab(area: Area, tab: Tab, pathname: string): Tab | undefined {
  const seg = pathname.slice(area.to.length + 1 + tab.path.length + 1).split('/')[0]
  return tab.tabs?.find((t) => t.path === seg)
}
