/**
 * Menu principal: as três áreas do backoffice. Uma área pode ter abas; a
 * que ainda não tem abre uma página única.
 */
export interface Tab {
  label: string
  /** Caminho relativo à área (ex.: "contratos"). */
  path: string
  description: string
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
      { label: 'Contratos', path: 'contratos', description: 'Contratos das escolas.' },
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
