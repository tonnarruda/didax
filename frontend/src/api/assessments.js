import { apiURL, authFetch, identityHeaders, request } from './client.js'
import { postWithProgress } from './stream.js'

const base = '/assessments'

export function list(filters = {}, signal) {
  return request(base, { query: filters, signal })
}

export function get(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function create(assessment, signal) {
  return request(base, { method: 'POST', body: assessment, signal })
}

export function update(id, patch, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch, signal })
}

export function remove(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'DELETE', signal })
}

/**
 * Com `onProgress`, pede o stream e chama onProgress({ done, total, retry })
 * a cada questão que a IA termina de escrever.
 */
export function generate(input, signal, onProgress = null) {
  if (onProgress) return postWithProgress(`${base}/generate`, input, { signal, onProgress })
  return request(`${base}/generate`, { method: 'POST', body: input, signal })
}

export function fromHandoff(seed, signal) {
  return request(`${base}/from-handoff`, { method: 'POST', body: seed, signal })
}

export function publish(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/publish`, { method: 'POST', signal })
}

function exportQuery(format, options = {}) {
  const params = new URLSearchParams({
    format,
    include_header: String(Boolean(options.include_header)),
    header_variant: String(options.header_variant ?? 0),
    layout: options.layout || 'one_column',
    include_points: String(Boolean(options.include_points)),
    include_source: String(Boolean(options.include_source)),
    include_answer_key: String(Boolean(options.include_answer_key)),
  })
  // PDF com a folha de respostas de cada aluno na frente (P1).
  if (format === 'pdf' && options.with_sheets) {
    params.set('with_sheets', 'true')
    if (options.class_id) params.set('class_id', options.class_id)
  }
  return params.toString()
}

/** Baixa a prova: html, docx ou pdf (os dois últimos gerados no servidor). */
export async function exportAssessment(id, format, options = {}) {
  const response = await authFetch(
    `${apiURL(`${base}/${encodeURIComponent(id)}/export`)}?${exportQuery(format, options)}`,
    { headers: identityHeaders(), credentials: 'include' },
  )
  if (!response.ok) {
    const payload = await response.json().catch(() => null)
    throw new Error(payload?.error?.message ?? `HTTP ${response.status}`)
  }

  const disposition = response.headers.get('Content-Disposition') ?? ''
  const match = /filename="([^"]+)"/.exec(disposition)
  const filename = match?.[1] ?? `prova.${{ docx: 'docx', pdf: 'pdf' }[format] ?? 'html'}`

  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}


/** Resultado da avaliação por habilidade BNCC (F1-14); classId opcional. */
export function skillResults(id, classId = '', signal) {
  return request(`${base}/${encodeURIComponent(id)}/skill-results`, { query: { class_id: classId }, signal })
}

/**
 * Correção de discursiva por questão (PRD correcao-discursiva-por-questao,
 * P3): grupos de respostas iguais da turma, com a nota atual e quantas respostas vão para a IA.
 */
export function openAnswers(id, classId, signal) {
  return request(`${base}/${encodeURIComponent(id)}/open-answers`, { query: { class_id: classId }, signal })
}

/** Corrige a turma com IA: mode "now" (na hora) ou "background" (fila). */
export function gradeOpenWithAI(id, { classId, mode = 'now', itemIndexes } = {}, signal) {
  return request(`${base}/${encodeURIComponent(id)}/open-grades/ai`, {
    method: 'POST',
    body: { class_id: classId, mode, ...(itemIndexes ? { item_indexes: itemIndexes } : {}) },
    signal,
  })
}

/** Conclui uma questão para a turma, com a nota de cada grupo. */
export function concludeOpenQuestion(id, { classId, itemIndex, grades, confirmGraded = false }, signal) {
  return request(`${base}/${encodeURIComponent(id)}/open-grades`, {
    method: 'POST',
    body: { class_id: classId, item_index: itemIndex, grades, confirm_graded: confirmGraded },
    signal,
  })
}

/** Alunos da turma com a situação da correção (tela única, PRD correcao-unificada). */
export function correction(id, classId, signal) {
  return request(`${base}/${encodeURIComponent(id)}/correction`, { query: { class_id: classId }, signal })
}
