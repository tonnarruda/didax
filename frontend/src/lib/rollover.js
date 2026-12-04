// Virada do ano letivo (F1-18): regras da tela, separadas para teste.

/**
 * Ano de origem sugerido: no segundo semestre, o ano atual (montar o
 * seguinte em dezembro); no primeiro, o anterior (a virada feita em janeiro).
 */
export function defaultFromYear(today) {
  const y = today.getFullYear()
  return today.getMonth() >= 6 ? y : y - 1
}

/** Turmas já passadas que continuam ativas: as que "encerrar" alcança. */
export function rolloverPending(items = []) {
  return items.filter((it) => it.promoted_to && it.status === 'active').length
}

/** Aviso da turma que fecha uma etapa. */
export function stageNote(stage) {
  if (stage === 'fundamental') return 'Fim do fundamental: marque só se os alunos seguem para o médio na escola.'
  if (stage === 'medio') return 'Fim do médio: a turma se forma. Normalmente não é passada.'
  return ''
}

/** Resumo do que está marcado e do que já foi feito. */
export function rolloverCounts(items = [], rows = {}) {
  const done = items.filter((it) => it.promoted_to).length
  const chosen = items.filter((it) => !it.promoted_to && rows[it.class_id]?.on).length
  const parts = [`${chosen} de ${items.length - done} ${items.length - done === 1 ? 'turma marcada' : 'turmas marcadas'}`]
  if (done) parts.push(`${done} já ${done === 1 ? 'passada' : 'passadas'}`)
  return parts.join(' · ')
}
