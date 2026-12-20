/** Converte item da home em rota do frontend. */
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

export function shortDate(iso) {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'
  return date.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
}

export function relativeDate(iso) {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'
  const now = new Date()
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const startOfDate = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  const dayDiff = Math.round((startOfToday - startOfDate) / 86400000)
  const time = date.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
  if (dayDiff === 0) return `Hoje, ${time}`
  if (dayDiff === 1) return `Ontem, ${time}`
  return date.toLocaleDateString('pt-BR')
}
