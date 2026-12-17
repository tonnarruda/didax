/**
 * Tela única de correção de uma avaliação numa turma (PRD
 * correcao-unificada, 5.2). Regras puras, sem DOM.
 */

/** Situação do aluno: rótulo e tom do selo. */
export const ROSTER_STATUS = {
  missing: { label: 'Sem entrega', tone: 'neutral' },
  review: { label: 'Discursiva a revisar', tone: 'warning' },
  pending: { label: 'Falta concluir', tone: 'warning' },
  graded: { label: 'Corrigida', tone: 'positive' },
}

export function rosterStatus(row) {
  return ROSTER_STATUS[row?.status] ?? ROSTER_STATUS.missing
}

/** "Prova impressa", "Pelo app". */
export function originLabel(row) {
  if (!row?.submission_id) return ''
  return row.origin === 'import' ? 'Prova impressa' : 'Pelo app'
}

const OPEN = new Set(['queued', 'processing', 'needs_review', 'failed'])

/**
 * Páginas enviadas que ainda pedem atenção: na fila, lendo, em revisão ou não
 * lidas. As sem turma (QR ilegível) entram em todas as turmas da avaliação.
 */
export function problemPages(batches = [], classId = '') {
  const out = []
  for (const b of batches ?? []) {
    for (const p of b.pages ?? []) {
      if (!OPEN.has(p.status)) continue
      if (p.class_id && classId && p.class_id !== classId) continue
      out.push(p)
    }
  }
  return out
}

/**
 * Lotes que ainda têm página aberta (a lista de lotes traz só os contadores):
 * a tela busca as páginas só deles.
 */
export function openBatches(batches = []) {
  return (batches ?? []).filter((b) => [...OPEN].some((st) => (b.counts?.[st] ?? 0) > 0))
}

/** Há página sendo lida (a tela atualiza sozinha). */
export function readingPages(pages = []) {
  return pages.some((p) => p.status === 'queued' || p.status === 'processing')
}

/** Contadores do topo: "12 de 35 entregues · 4 a revisar · 8 corrigidas". */
export function countsText(counts) {
  if (!counts) return ''
  const parts = [`${counts.received ?? 0} de ${counts.students ?? 0} ${counts.students === 1 ? 'entregue' : 'entregues'}`]
  const toReview = (counts.review ?? 0) + (counts.pending ?? 0)
  if (toReview) parts.push(`${toReview} a revisar`)
  parts.push(`${counts.graded ?? 0} ${counts.graded === 1 ? 'corrigida' : 'corrigidas'}`)
  return parts.join(' · ')
}
