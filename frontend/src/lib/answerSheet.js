/**
 * O que a folha de respostas com QR comporta (espelha
 * backend/internal/domain/answersheet): bolhas para as objetivas e, na Área do
 * professor, uma linha de nota para cada discursiva com nota até 10 e múltipla
 * de 0,5, no máximo 10 linhas (PRD correcao-impressa-sem-ia, RN-P2-01 a P2-04).
 */

export const MAX_OBJECTIVE = 90
export const MAX_OBJECTIVE_WITH_GRADES = 66
export const MAX_CHOICES = 5
export const MAX_GRADE_ROWS = 10
export const MAX_GRADE_POINTS = 10

const isObjective = (item) => item?.type === 'mcq' || item?.type === 'true_false'

/** A discursiva cabe numa linha de nota? */
export function gradeRowEligible(points) {
  const p = Number(points)
  if (!Number.isFinite(p) || p <= 0 || p > MAX_GRADE_POINTS) return false
  return Math.abs(p * 2 - Math.round(p * 2)) < 1e-9
}

/**
 * Resume a folha da avaliação: ok, motivo (quando não cabe), números (1…) das
 * objetivas, das discursivas com linha de nota e das que ficam no rodapé.
 */
export function sheetSupport(items = []) {
  const objective = []
  const gradeRows = []
  const footer = []
  let tooManyChoices = null
  items.forEach((item, i) => {
    if (isObjective(item)) {
      objective.push(i + 1)
      if (item.type === 'mcq' && (item.choices?.length ?? 0) > MAX_CHOICES && tooManyChoices === null) tooManyChoices = i + 1
      return
    }
    if (gradeRowEligible(item?.points) && gradeRows.length < MAX_GRADE_ROWS) gradeRows.push(i + 1)
    else footer.push(i + 1)
  })
  if (tooManyChoices !== null) {
    return { ok: false, reason: `A questão ${tooManyChoices} tem mais de ${MAX_CHOICES} alternativas; a folha de respostas aceita até ${MAX_CHOICES}.`, objective, gradeRows: [], footer: [] }
  }
  if (objective.length > MAX_OBJECTIVE) {
    return { ok: false, reason: `A prova tem ${objective.length} questões objetivas; a folha de respostas aceita até ${MAX_OBJECTIVE}.`, objective, gradeRows: [], footer: [] }
  }
  // Objetivas demais para a Área do professor: a folha sai sem ela.
  if (gradeRows.length > 0 && objective.length > MAX_OBJECTIVE_WITH_GRADES) {
    footer.push(...gradeRows)
    footer.sort((a, b) => a - b)
    gradeRows.length = 0
  }
  if (objective.length === 0 && gradeRows.length === 0) {
    return { ok: false, reason: 'A prova não tem questões que a folha de respostas lê: objetivas, ou discursivas com nota até 10 em meios pontos.', objective, gradeRows, footer }
  }
  return { ok: true, reason: '', objective, gradeRows, footer }
}

const list = (nums) => nums.join(', ')

/** Uma frase sobre o que a folha traz, para os modais. */
export function sheetSummary(support) {
  if (!support.ok) return support.reason
  const parts = []
  if (support.objective.length > 0) {
    parts.push(`${support.objective.length} ${support.objective.length === 1 ? 'questão objetiva' : 'questões objetivas'} com bolhas para o aluno`)
  }
  if (support.gradeRows.length > 0) {
    parts.push(`${support.gradeRows.length === 1 ? 'a discursiva' : 'as discursivas'} ${list(support.gradeRows)} com linha de nota para você pintar`)
  }
  let text = parts.join(' · ')
  if (support.footer.length > 0) {
    text += ` · ${support.footer.length === 1 ? 'a discursiva' : 'as discursivas'} ${list(support.footer)} ${support.footer.length === 1 ? 'fica' : 'ficam'} fora e você dá a nota depois`
  }
  return text
}
