/**
 * Nota por questão da correção (regras puras, sem DOM). O servidor manda
 * item_scores; a tela só soma para mostrar a prévia ao professor e o total
 * das discursivas de correção antiga ao aluno.
 */

/** Peso da questão na correção: peso <= 0 conta como 1, como no servidor. */
export function itemMax(item) {
  const n = Number(item?.points)
  return Number.isFinite(n) && n > 0 ? n : 1
}

/** item_scores por índice da questão. */
export function scoresByIndex(itemScores = []) {
  const map = {}
  for (const it of itemScores ?? []) map[it.item_index] = it
  return map
}

/**
 * Pontos das discursivas como texto para os campos do professor, a partir de
 * item_scores (só as que têm nota).
 */
export function openPointsFromScores(items = [], itemScores = []) {
  const byIndex = scoresByIndex(itemScores)
  const out = {}
  items.forEach((item, i) => {
    const p = byIndex[i]?.points
    if (item.type === 'open' && p !== null && p !== undefined) out[i] = String(p)
  })
  return out
}

/** Lê o texto do campo como número (aceita vírgula); null se vazio ou inválido. */
export function parsePoints(raw) {
  if (raw === null || raw === undefined) return null
  const text = String(raw).trim().replace(',', '.')
  if (text === '') return null
  const n = Number(text)
  return Number.isFinite(n) ? n : null
}

/**
 * Prévia da nota do professor: objetivas de item_scores (gabarito) e
 * discursivas dos campos. missing lista as discursivas sem pontos válidos
 * (vazias ou fora de 0..peso); com missing, score é null.
 */
export function previewScore(items = [], itemScores = [], openPoints = {}) {
  const byIndex = scoresByIndex(itemScores)
  let earned = 0
  let total = 0
  const missing = []
  items.forEach((item, i) => {
    const max = itemMax(item)
    total += max
    if (item.type === 'open') {
      const p = parsePoints(openPoints[i])
      if (p === null || p < 0 || p > max) missing.push(i)
      else earned += p
      return
    }
    earned += Number(byIndex[i]?.points ?? 0)
  })
  const score = missing.length || total <= 0 ? null : Math.round((earned / total) * 100) / 10
  return { earned: round2(earned), total: round2(total), score, missing }
}

/** Campo de pontos de cada discursiva, para o POST /grade. */
export function openPointsPayload(items = [], openPoints = {}) {
  const out = []
  items.forEach((item, i) => {
    if (item.type === 'open') out.push({ item_index: i, points: parsePoints(openPoints[i]) })
  })
  return out
}

/**
 * Correção antiga: discursivas sem nota individual. Devolve quanto elas
 * somaram no total (nota × pontos da prova ÷ 10 − objetivas) e o máximo, ou
 * null se toda questão tem nota.
 */
export function legacyOpenTotal(score, items = [], itemScores = []) {
  const byIndex = scoresByIndex(itemScores)
  let total = 0
  let known = 0
  let openMax = 0
  items.forEach((item, i) => {
    const max = itemMax(item)
    total += max
    const p = byIndex[i]?.points
    if (p === null || p === undefined) {
      if (item.type === 'open') openMax += max
      return
    }
    known += Number(p)
  })
  if (openMax === 0 || score === null || score === undefined) return null
  const earned = Math.max(0, Math.min(openMax, (Number(score) * total) / 10 - known))
  return { earned: Math.round(earned * 10) / 10, max: round2(openMax) }
}

/**
 * Origem da nota da questão. O aluno só vê "gabarito": numa correção concluída
 * a nota é do professor, mesmo que ele tenha aceitado a sugestão da IA (QA
 * 2026-11-29: "sugerido pela IA" dava a entender que ninguém revisou).
 * Discursiva em branco vale 0 sem passar pela IA, então não leva "IA".
 */
export function sourceLabel(score, { isStudent = false, graded = false, answered = true } = {}) {
  const source = score?.source
  if (!source) return ''
  if (source === 'answer_key') return 'gabarito'
  if (isStudent) return ''
  // Nota pintada pelo professor na folha de respostas (PRD
  // correcao-impressa-sem-ia, RN-P2-07): a resposta está no caderno, não no
  // Didax, então não é "em branco".
  if (source === 'sheet') return graded ? 'folha do professor' : 'lida da folha, a confirmar'
  if (!answered) return 'em branco'
  // Correção por questão (P3): respondida e ainda sem nota; ou nota que veio
  // da mesma resposta corrigida antes na escola (RN-P3-15).
  if (source === 'pending') return 'a corrigir'
  if (!graded && score.cache === 'ai') return 'mesma resposta corrigida antes (IA)'
  if (!graded && score.cache === 'self') return 'mesma resposta corrigida antes por você'
  if (!graded && score.cache === 'teacher') return 'mesma resposta corrigida antes por um professor'
  if (source === 'teacher') return 'professor'
  if (source === 'ai') return graded ? 'IA, revisado pelo professor' : 'sugerido pela IA'
  return ''
}

/** "0,5", "1", "0,25": pontos sem zeros à direita. */
export function pointsLabel(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  return n.toLocaleString('pt-BR', { maximumFractionDigits: 2 })
}

function round2(n) {
  return Math.round(n * 100) / 100
}
