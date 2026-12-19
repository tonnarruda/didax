/**
 * Prova a partir de planos de aula: o professor escolhe até MAX_PLANS planos
 * (os dele e os compartilhados com ele) e a IA cobre o que foi ensinado neles,
 * com ao menos uma questão por plano.
 */

export const MAX_PLANS = 10

/** O que o formulário guarda de cada plano escolhido. */
export function planChoice(plan) {
  return {
    id: plan.id,
    title: plan.info?.title || plan.title || 'Plano sem título',
    updated_at: plan.updated_at ?? '',
  }
}

/**
 * Marca ou desmarca um plano. Acima do limite, não acrescenta: devolve a
 * mesma lista.
 */
export function togglePlan(selected = [], plan) {
  if (selected.some((p) => p.id === plan.id)) return selected.filter((p) => p.id !== plan.id)
  if (selected.length >= MAX_PLANS) return selected
  return [...selected, planChoice(plan)]
}

/**
 * Aviso quando há mais planos que questões: algum plano fica sem questão.
 * Vazio quando está tudo certo.
 */
export function plansCoverageWarning(planCount, questionCount) {
  const n = Number(planCount) || 0
  const q = Number(questionCount) || 0
  if (n === 0 || q >= n) return ''
  return `Você escolheu ${n} planos e a prova tem ${q} ${q === 1 ? 'questão' : 'questões'}: algum plano vai ficar sem questão. Para cobrir todos, peça pelo menos ${n} questões.`
}

/** Data curta de atualização do plano: "atualizado em 03/12". */
export function planUpdatedLabel(iso) {
  const d = new Date(iso)
  if (!iso || Number.isNaN(d.getTime())) return ''
  return `atualizado em ${d.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit', timeZone: 'America/Sao_Paulo' })}`
}

/** plan_ids do pedido: só quando há planos (a API recusa campo desconhecido no Banco de Questões). */
export function planIdsPayload(plans = []) {
  const ids = [...new Set(plans.map((p) => p.id).filter(Boolean))]
  return ids.length ? { plan_ids: ids } : {}
}
