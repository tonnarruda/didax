/**
 * O que o caderno com QR comporta (espelha backend/internal/domain/answersheet,
 * PRD correcao-unificada D3): bolhas na folha de respostas para as objetivas e
 * um quadro na página "Respostas discursivas" para cada discursiva, que a IA lê.
 */

export const MAX_OBJECTIVE = 90
export const MAX_CHOICES = 5

const isObjective = (item) => item?.type === 'mcq' || item?.type === 'true_false'

/** Resume o caderno: ok, motivo (quando não cabe) e os números (1…) das objetivas e das discursivas. */
export function sheetSupport(items = []) {
  const objective = []
  const open = []
  let tooManyChoices = null
  items.forEach((item, i) => {
    if (isObjective(item)) {
      objective.push(i + 1)
      if (item.type === 'mcq' && (item.choices?.length ?? 0) > MAX_CHOICES && tooManyChoices === null) tooManyChoices = i + 1
      return
    }
    if (item?.type === 'open') open.push(i + 1)
  })
  if (tooManyChoices !== null) {
    return { ok: false, reason: `A questão ${tooManyChoices} tem mais de ${MAX_CHOICES} alternativas; a folha de respostas aceita até ${MAX_CHOICES}.`, objective, open }
  }
  if (objective.length > MAX_OBJECTIVE) {
    return { ok: false, reason: `A prova tem ${objective.length} questões objetivas; a folha de respostas aceita até ${MAX_OBJECTIVE}.`, objective, open }
  }
  if (objective.length === 0 && open.length === 0) {
    return { ok: false, reason: 'A prova ainda não tem questões.', objective, open }
  }
  return { ok: true, reason: '', objective, open }
}

const list = (nums) => nums.join(', ')

/** Uma frase sobre o que o caderno traz, para os modais. */
export function sheetSummary(support) {
  if (!support.ok) return support.reason
  const parts = []
  if (support.objective.length > 0) {
    parts.push(`${support.objective.length} ${support.objective.length === 1 ? 'questão objetiva' : 'questões objetivas'} com bolhas, corrigidas pelo gabarito`)
  }
  if (support.open.length > 0) {
    parts.push(`${support.open.length === 1 ? 'a discursiva' : 'as discursivas'} ${list(support.open)} com quadro para o aluno escrever, lido pela IA`)
  }
  return parts.join(' · ')
}
