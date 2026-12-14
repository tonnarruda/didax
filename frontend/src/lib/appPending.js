/**
 * "Para fazer agora" no Início do app do professor: o que espera por ele.
 * Só entra o que a API já entrega; nada de número inventado.
 *
 * - Provas para corrigir: correções com status "pending".
 * - Planos devolvidos: rascunho que o coordenador revisou e devolveu
 *   (tem review_comment e já não está aguardando revisão).
 */

/** Plano devolvido pelo coordenador, esperando ajuste do professor. */
export function isReturnedPlan(plan) {
  return plan?.status === 'draft' && !plan.awaiting_review && Boolean(plan.review_comment || plan.reviewed_at)
}

function plural(n, one, many) {
  return `${n} ${n === 1 ? one : many}`
}

/** Itens do "Para fazer agora", na ordem de urgência. Vazio quando não há nada. */
export function pendingItems({ corrections = [], plans = [] } = {}) {
  const out = []
  const toGrade = corrections.filter((c) => c?.status === 'pending').length
  if (toGrade > 0) {
    out.push({
      key: 'grade',
      label: `${plural(toGrade, 'prova', 'provas')} para corrigir`,
      to: '/correcoes?situacao=pendentes',
      tone: 'amber',
    })
  }
  const returned = plans.filter(isReturnedPlan)
  if (returned.length > 0) {
    out.push({
      key: 'returned',
      label: `${plural(returned.length, 'plano devolvido', 'planos devolvidos')} pelo coordenador`,
      to: returned.length === 1 ? `/planos/${returned[0].id}` : '/planos',
      tone: 'violet',
    })
  }
  return out
}
