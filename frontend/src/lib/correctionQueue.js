// "Correções pendentes" do professor (SPEC-023, D-18, D-19): uma lista só, uma
// linha por redação, com a situação e o próximo passo. O professor corrige com
// a IA (e aprova ou ajusta o resultado) ou corrige ele mesmo.
// Funções puras, testadas em correctionQueue.test.js.

/** Situações, na ordem em que aparecem (o que já dá para concluir primeiro). */
export const ROW_KINDS = {
  approve: { order: 0, label: 'A IA corrigiu', tone: 'teal' },
  manual_draft: { order: 1, label: 'Sua correção, falta publicar', tone: 'amber' },
  correct: { order: 2, label: 'Entregue', tone: 'violet' },
  validate: { order: 3, label: 'Conferir a leitura da foto', tone: 'amber' },
  failed: { order: 4, label: 'A IA não conseguiu corrigir: corrija você', tone: 'pink' },
  no_pack: { order: 5, label: 'Correção por IA indisponível: corrija você', tone: 'pink' },
  queued: { order: 6, label: 'Corrigindo com IA…', tone: 'neutral' },
}

/** Atividades das redações na lista, para o filtro (ordem alfabética). */
export function queueActivities(waiting = [], pending = [], scope = 'all') {
  const map = new Map()
  for (const r of correctionRows(waiting, pending, '', scope)) map.set(r.activityId, r.activityTitle)
  return [...map].map(([id, title]) => ({ id, title })).sort((a, b) => a.title.localeCompare(b.title, 'pt-BR'))
}

const WAIT_KIND = { correct: 'correct', validate: 'validate', retry: 'failed', no_pack: 'no_pack', queued: 'queued' }

/**
 * Junta "esperando você" (waiting) e as correções a aprovar (pending) numa lista
 * só: { kind, submission, result?, activityId, activityTitle, grade }.
 */
export function correctionRows(waiting = [], pending = [], activityId = '', scope = 'all') {
  const keep = (id) => !activityId || id === activityId
  // ENEM tem a própria aba: cada aba vê só as suas (scope 'enem' ou 'writing').
  const inScope = (enem) => scope === 'all' || (scope === 'enem' ? enem : !enem)
  const rows = []
  for (const p of pending) {
    if (!keep(p.submission?.activity_id) || !inScope(p.result?.enem_total != null)) continue
    rows.push({ kind: p.result?.manual ? 'manual_draft' : 'approve', submission: p.submission, result: p.result, activityId: p.submission?.activity_id, activityTitle: p.activity_title })
  }
  for (const w of waiting) {
    if (!keep(w.activity_id) || !WAIT_KIND[w.action] || !inScope(Boolean(w.enem))) continue
    rows.push({ kind: WAIT_KIND[w.action], submission: w.submission, activityId: w.activity_id, activityTitle: w.activity_title, grade: w.grade, enem: Boolean(w.enem) })
  }
  const when = (r) => new Date(r.submission?.submitted_at || 0).getTime()
  return rows.sort((a, b) => ROW_KINDS[a.kind].order - ROW_KINDS[b.kind].order || when(a) - when(b))
}

/** O que espera uma ação do professor (o número da aba): tudo menos o que a IA está corrigindo. */
export function pendingCount(waiting = [], pending = [], scope = 'all') {
  return correctionRows(waiting, pending, '', scope).filter((r) => r.kind !== 'queued').length
}

/** Próxima correção para aprovar depois de `currentId`: mesma atividade primeiro. */
export function nextReview(pending = [], currentId, activityId) {
  const others = pending.filter((x) => x.result?.id !== currentId)
  return (others.find((x) => x.submission?.activity_id === activityId) ?? others[0])?.result?.id ?? null
}

/**
 * Opções da janela "Corrigir" para cada situação (D-18, D-19). A primeira é a
 * principal. Quando a IA não conseguiu (falha) ou está indisponível para a
 * escola (sem pacote de correções do Letramento), corrigir à mão
 * vem primeiro.
 */
export function correctionOptions(kind) {
  const manual = { id: 'manual', title: 'Corrigir manualmente', text: 'Você escolhe o nível de cada critério da rubrica e escreve o feedback.' }
  switch (kind) {
    case 'approve':
      return [
        { id: 'open_ai', title: 'Ver a correção da IA', text: 'A IA já corrigiu. Confira os níveis e o feedback, aprove ou ajuste antes de publicar.' },
        { ...manual, text: 'Descarta a sugestão da IA: você escolhe os níveis e escreve o feedback.' },
      ]
    case 'failed':
      return [
        { ...manual, text: 'A IA não conseguiu corrigir esta redação. Corrija pela rubrica.' },
        { id: 'retry', title: 'Tentar de novo com IA', text: 'Pede a correção à IA outra vez.' },
      ]
    // O professor nunca vê saldo: só que a IA está indisponível e o que fazer.
    case 'no_pack':
      return [
        { ...manual, text: 'A correção por IA está indisponível no momento. Corrija pela rubrica, sem esperar.' },
        { id: 'follow', title: 'Esperar a correção da IA', text: 'A redação fica na fila e a IA corrige sozinha quando voltar. Em caso de dúvida, fale com a coordenação.' },
      ]
    case 'queued':
      return [
        { id: 'follow', title: 'Acompanhar a correção da IA', text: 'A IA está corrigindo. O resultado abre quando ficar pronto.' },
        { ...manual, disabled: true, text: 'Disponível quando a IA terminar.' },
      ]
    case 'validate':
      return [
        { id: 'ai', title: 'Corrigir com IA', text: 'Antes, você confere a leitura da foto; depois a IA corrige e você aprova ou ajusta.' },
        manual,
      ]
    default:
      return [{ id: 'ai', title: 'Corrigir com IA', text: 'A IA sugere o nível de cada critério e o feedback. Você confere, aprova ou ajusta antes de publicar.' }, manual]
  }
}

/** A rubrica é a matriz ENEM (pontos de 0 a 200 por competência). */
export function isEnemRubric(rubric) {
  return rubric?.kind === 'enem'
}

/**
 * Total da matriz ENEM com os níveis escolhidos ({ chave: código }): soma dos
 * pontos, quantas competências já têm nível e o máximo. A nota que vale é a
 * do servidor; esta é a conta que o professor vê enquanto escolhe.
 */
export function enemTotal(rubric, levels = {}) {
  let total = 0
  let chosen = 0
  let max = 0
  for (const c of rubric?.criteria ?? []) {
    max += Math.max(0, ...(c.levels ?? []).map((l) => l.points ?? 0))
    const l = (c.levels ?? []).find((x) => x.code === levels[c.key])
    if (l) {
      total += l.points ?? 0
      chosen++
    }
  }
  return { total, chosen, count: rubric?.criteria?.length ?? 0, max }
}
