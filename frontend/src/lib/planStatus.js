/**
 * Status do plano de aula como a tela mostra: rótulo e tom do selo.
 *
 * "Em aprovação" não é um status do backend: é um rascunho com
 * awaiting_review. Lista e editor usam esta função para não divergirem.
 */
const STATUS = {
  published: { label: 'Publicado', tone: 'positive' },
  archived: { label: 'Arquivado', tone: 'neutral' },
  trashed: { label: 'Na lixeira', tone: 'neutral' },
}

/** Rascunho enviado ao coordenador e ainda não aprovado nem devolvido. */
export function isAwaitingReview(plan) {
  return plan?.status === 'draft' && Boolean(plan.awaiting_review)
}

export function planStatus(plan) {
  if (plan?.status === 'draft') {
    return { label: isAwaitingReview(plan) ? 'Em aprovação' : 'Rascunho', tone: 'warning' }
  }
  return STATUS[plan?.status] ?? { label: plan?.status ?? '', tone: 'neutral' }
}
