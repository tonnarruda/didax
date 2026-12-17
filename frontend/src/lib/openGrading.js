/**
 * Correção de discursiva por questão, para a turma inteira (PRD
 * correcao-discursiva-por-questao, P3). Regras puras da tela, sem DOM: o
 * servidor manda os grupos de respostas iguais com a nota atual; a tela guarda
 * o que o professor mudou e monta o pedido de "Concluir a questão".
 */
import { parsePoints, pointsLabel } from './itemScores.js'

/** Origem da nota do grupo, na língua do professor (RN-P3-15 e RN-P3-23). */
export function originLabel(group) {
  if (!group || group.points === null || group.points === undefined) return 'sem nota ainda'
  switch (group.cache) {
    case 'ai':
      return 'mesma resposta corrigida antes (IA)'
    case 'self':
      return 'mesma resposta corrigida antes por você'
    case 'teacher':
      return 'mesma resposta corrigida antes por um professor da escola'
    default:
  }
  switch (group.source) {
    case 'ai':
      return group.reviewed ? 'IA, revisada pelo professor' : 'sugerido pela IA'
    case 'teacher':
      return 'professor'
    case 'sheet':
      return 'folha do professor'
    default:
      return ''
  }
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/**
 * Painel de custo (RN-P3-02): "33 respostas · 20 distintas · 8 já corrigidas
 * antes · 12 novas para a IA · 2 créditos".
 */
export function estimateText(est) {
  if (!est || !est.answers) return 'Nenhuma resposta escrita nesta turma ainda'
  const parts = [plural(est.answers, 'resposta', 'respostas')]
  if (est.groups !== est.answers) parts.push(plural(est.groups, 'distinta', 'distintas'))
  if (est.suggested) parts.push(`${est.suggested} com nota`)
  if (est.cached) parts.push(`${est.cached} já ${est.cached === 1 ? 'corrigida' : 'corrigidas'} antes`)
  if (est.new) parts.push(`${est.new} ${est.new === 1 ? 'nova' : 'novas'} para a IA`)
  parts.push(plural(est.credits ?? 0, 'crédito', 'créditos'))
  return parts.join(' · ')
}

/** Rótulo do botão da IA conforme o que falta (seção 13 do PRD). */
export function aiButton(est) {
  if (!est || (!est.new && !est.cached)) return { label: 'Tudo já tem nota', disabled: true }
  if (!est.new) return { label: 'Aplicar as notas já corrigidas · 0 crédito', disabled: false }
  return { label: 'Corrigir a turma com IA', disabled: false }
}

/** Atalhos de teclado (RN-P3-21): a ação de cada tecla. */
export function shortcut(key) {
  switch (String(key).toLowerCase()) {
    case 'a':
      return 'accept'
    case '0':
      return 'zero'
    case 'm':
      return 'half'
    case 'c':
      return 'full'
    case 'enter':
      return 'next'
    case 'arrowdown':
      return 'down'
    case 'arrowup':
      return 'up'
    default:
      return ''
  }
}

/** Pontos de um atalho: zero, metade (meio ponto mais perto) ou cheia. */
export function quickPoints(action, max) {
  const m = Number(max) || 1
  if (action === 'zero') return 0
  if (action === 'full') return m
  if (action === 'half') return Math.round(m) === m ? Math.round(m * 10 / 2) / 10 : Math.round((m / 2) * 100) / 100
  return null
}

/**
 * Linhas da questão: um grupo vira uma linha; o grupo desfeito (RN-P3-10)
 * vira uma linha por aluno, com a mesma nota de partida.
 */
export function rowsOf(question, split = {}) {
  const rows = []
  for (const g of question?.groups ?? []) {
    if (split[g.key] && g.students.length > 1) {
      for (const st of g.students) rows.push({ id: `${g.key}:${st.submission_id}`, group: g, students: [st] })
    } else {
      rows.push({ id: g.key, group: g, students: g.students })
    }
  }
  return rows
}

/** Nota em edição da linha: o que o professor digitou ou a do grupo. */
export function rowPoints(row, edits = {}) {
  const e = edits[row.id]
  if (e && e.points !== undefined) return e.points
  const p = row.group.points
  return p === null || p === undefined ? '' : String(p)
}

export function rowComment(row, edits = {}) {
  const e = edits[row.id]
  if (e && e.comment !== undefined) return e.comment
  return row.group.comment ?? ''
}

/** A linha ficou com a nota mostrada, sem mudança (aceitar = "A"). */
export function rowAccepted(row, edits = {}) {
  const shown = row.group.points
  if (shown === null || shown === undefined) return false
  const p = parsePoints(rowPoints(row, edits))
  const e = edits[row.id] ?? {}
  return p === Number(shown) && (e.comment === undefined || e.comment === (row.group.comment ?? ''))
}

/**
 * Pedido de "Concluir a questão" (RF-03): uma nota por linha. missing são as
 * linhas sem nota válida (vazia ou fora de 0..máxima): com missing, não envia.
 */
export function concludePayload(question, rows, edits = {}) {
  const max = Number(question?.max) || 1
  const grades = []
  const missing = []
  for (const row of rows) {
    const p = parsePoints(rowPoints(row, edits))
    if (p === null || p < 0 || p > max) {
      missing.push(row.id)
      continue
    }
    const accepted = rowAccepted(row, edits)
    grades.push({
      submission_ids: row.students.map((s) => s.submission_id),
      points: p,
      comment: p >= max ? '' : rowComment(row, edits).trim(),
      accepted,
    })
  }
  return { grades, missing }
}

/** Situação da questão para a aba: "concluída", "3 sem nota" ou "a revisar". */
export function questionStatus(question) {
  if (!question) return ''
  if (!question.groups?.length) return question.blank?.length ? 'só em branco' : 'sem respostas'
  if (question.concluded) return 'concluída'
  const noGrade = question.groups.filter((g) => g.points === null || g.points === undefined).length
  return noGrade ? `${noGrade} sem nota` : 'a revisar'
}

/** Aviso da correção em segundo plano (RN-P3-29). */
export function jobText(job) {
  if (!job) return null
  const at = (iso) => (iso ? new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' }) : '')
  if (job.status === 'running') {
    return { tone: 'info', text: `A IA está corrigindo em segundo plano (enviado às ${at(job.created_at)}). Pode sair desta tela: um aviso chega quando terminar.` }
  }
  if (job.status === 'failed') {
    return { tone: 'warning', text: `A correção em segundo plano não terminou: ${job.error || 'a fila não respondeu'}. O crédito voltou; corrija na hora.` }
  }
  if (job.failed_units > 0) {
    return { tone: 'warning', text: `Correção em segundo plano concluída às ${at(job.finished_at)}, mas parte das respostas ficou sem nota da IA (o crédito delas voltou).` }
  }
  return { tone: 'success', text: `Correção em segundo plano concluída às ${at(job.finished_at)}.` }
}

/** Resumo do que a IA fez, para o aviso depois do clique. */
export function runSummary(out) {
  if (!out) return ''
  const parts = []
  if (out.from_ai) parts.push(`${plural(out.from_ai, 'resposta corrigida', 'respostas corrigidas')} pela IA`)
  if (out.from_cache) parts.push(`${plural(out.from_cache, 'veio', 'vieram')} de correções anteriores`)
  if (!parts.length) parts.push('Nada novo para corrigir')
  parts.push(`${plural(out.credits ?? 0, 'crédito', 'créditos')}`)
  return parts.join(' · ') + '.'
}

export { pointsLabel }
