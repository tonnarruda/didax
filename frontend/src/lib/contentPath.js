/** Converte item da biblioteca/home em rota do frontend. */
export function contentHref(item) {
  if (!item) return '/'
  switch (item.type) {
    case 'plan':
      return `/planos/${item.id}`
    case 'assessment':
      return `/avaliacoes/${item.id}`
    case 'material':
      return `/materiais/${item.id}`
    case 'question':
      return '/banco-de-questoes'
    default:
      return '/'
  }
}

export const typeLabel = {
  plan: 'Plano',
  assessment: 'Avaliação',
  material: 'Material',
  question: 'Questão',
}
