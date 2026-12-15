/** Porcentagem no formato da tela: 62,5% / 75%. */
export function percentLabel(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  return `${n.toLocaleString('pt-BR', { maximumFractionDigits: 1 })}%`
}

/**
 * Notas do resultado por habilidade (F1-14): quantas correções entraram e o
 * que ficou de fora, para o número não parecer maior do que é.
 */
export function skillResultsNotes(data, kind = 'bncc') {
  if (!data) return []
  const notes = []
  const counted = Number(data.counted ?? 0)
  notes.push(counted === 1 ? 'Baseado em 1 correção concluída.' : `Baseado em ${counted} correções concluídas.`)
  const pending = Number(data.pending ?? 0)
  if (pending > 0) {
    notes.push(pending === 1 ? '1 correção pendente ainda não entra.' : `${pending} correções pendentes ainda não entram.`)
  }
  const without = Number(data.without_detail ?? 0)
  if (without > 0) {
    notes.push(without === 1
      ? '1 correção sem nota por questão (feita antes da atualização ou só pela nota total) não entra.'
      : `${without} correções sem nota por questão (feitas antes da atualização ou só pela nota total) não entram.`)
  }
  const items = data.items_without_skill ?? []
  if (kind === 'saeb') {
    // O descritor é copiado na correção (SPEC-022 SA-03): pôr descritor
    // depois não muda correção já feita.
    if (items.length === 1) notes.push(`A questão ${items[0]} estava sem descritor do Saeb quando foi corrigida e não aparece aqui.`)
    if (items.length > 1) notes.push(`As questões ${items.join(', ')} estavam sem descritor do Saeb quando foram corrigidas e não aparecem aqui.`)
    return notes
  }
  if (items.length === 1) notes.push(`A questão ${items[0]} não tem habilidade BNCC e não aparece aqui.`)
  if (items.length > 1) notes.push(`As questões ${items.join(', ')} não têm habilidade BNCC e não aparecem aqui.`)
  return notes
}
