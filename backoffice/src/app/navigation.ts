/**
 * Menu principal: as três áreas do backoffice. Cada área começa vazia e
 * ganha suas telas conforme o redesenho avança.
 */
export interface Area {
  label: string
  to: string
  description: string
}

export const AREAS: Area[] = [
  { label: 'Operação', to: '/operacao', description: 'Escolas, pessoas e o dia a dia da plataforma.' },
  { label: 'Negócio', to: '/negocio', description: 'Planos, contratos e receita.' },
  { label: 'Tecnologia', to: '/tecnologia', description: 'IA, provedores e saúde do sistema.' },
]

/** Área ativa: a que casa com o início do caminho. */
export function activeArea(pathname: string): Area | undefined {
  return AREAS.find((a) => pathname === a.to || pathname.startsWith(a.to + '/'))
}
