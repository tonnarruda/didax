/**
 * Quiz ao vivo, lado do professor (SPEC-020): o documento, a IA, a abertura
 * da sala, os comandos e o relatório.
 */

import { ApiError, ErrorCode, apiURL, authFetch, identityHeaders, request } from './client.js'
import { apiErrorFrom, postWithProgress, readEventStream } from './stream.js'

const base = '/quizzes'
const one = (id) => `${base}/${encodeURIComponent(id)}`

export const list = (filters = {}, signal) => request(base, { query: filters, signal })
export const get = (id, signal) => request(one(id), { signal })
export const create = (body = {}) => request(base, { method: 'POST', body })
export const update = (id, body) => request(one(id), { method: 'PATCH', body })
export const trash = (id) => request(one(id), { method: 'DELETE' })
export const restore = (id) => request(`${one(id)}/restore`, { method: 'POST' })
export const duplicate = (id) => request(`${one(id)}/duplicate`, { method: 'POST' })

/** Importa questões do banco (QZ-05): `{ quiz, skipped }`. */
export const importQuestions = (id, expectedVersion, questionIds) =>
  request(`${one(id)}/import-questions`, { method: 'POST', body: { expected_version: expectedVersion, question_ids: questionIds } })

/** Pede uma mudança à IA (QZ-07): `{ proposal, base_version }`, nada gravado. */
export const aiEdit = (id, instruction) => request(`${one(id)}/ai-edit`, { method: 'POST', body: { instruction } })

/**
 * Gera com IA (QZ-06), com progresso por pergunta. Com arquivo de apoio, vai
 * em multipart (payload + reference_file).
 */
export async function generate(briefing, { file, signal, onProgress } = {}) {
  if (!file) return postWithProgress(`${base}/generate`, briefing, { signal, onProgress })
  const form = new FormData()
  form.append('payload', JSON.stringify(briefing))
  form.append('reference_file', file, file.name)
  const url = new URL(apiURL(`${base}/generate`), window.location.origin)
  url.searchParams.set('stream', '1')
  let response
  try {
    response = await authFetch(url, { method: 'POST', headers: identityHeaders(), body: form, signal })
  } catch (cause) {
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }
  if ((response.headers.get('Content-Type') ?? '').startsWith('text/event-stream')) {
    return readEventStream(response, 'result', onProgress)
  }
  const json = await response.json().catch(() => null)
  if (!response.ok) throw apiErrorFrom(json?.error, response.status)
  return json
}

/** Envia a imagem crua de uma pergunta (QZ-04): `{ id, content_type }`. */
export async function uploadImage(file) {
  const response = await authFetch(apiURL('/quiz-images'), {
    method: 'POST',
    headers: { ...identityHeaders(), 'Content-Type': file.type || 'application/octet-stream' },
    body: file,
  })
  const json = await response.json().catch(() => null)
  if (!response.ok) throw apiErrorFrom(json?.error, response.status)
  return json
}

/**
 * Imagem como data URL. A CSP do app aceita `data:` e não `blob:`, e a rota
 * pede Bearer (não serve em <img src> direto).
 */
export async function imageDataURL(imageId, signal) {
  const response = await authFetch(apiURL(`/quiz-images/${encodeURIComponent(imageId)}`), { headers: identityHeaders(), signal })
  if (!response.ok) return ''
  return blobToDataURL(await response.blob())
}

export function blobToDataURL(blob) {
  return new Promise((resolve) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = () => resolve('')
    reader.readAsDataURL(blob)
  })
}

// ---------------------------------------------------------------- partida --

/** Abre a sala (QZ-20); devolve a visão do telão. */
export const openSession = (quizId, options) => request(`${one(quizId)}/sessions`, { method: 'POST', body: options })
/**
 * Abre a sala no modo Clássico, aceitando quem não tem conta, e vai para o
 * telão. Desde 07/12/2026 o quiz é só Clássico e não há tela de configuração:
 * a opção de aceitar jogadores sem conta fica no lobby do telão.
 */
export async function playQuiz(quizId) {
  const view = await openSession(quizId, { mode: 'classic', allow_anonymous: true })
  window.location.assign(`/telao/${view.session_id}`)
}
export const sessions = (quizId, signal) => request(`${one(quizId)}/sessions`, { signal })
export const hostView = (sessionId, signal) => request(`/live/sessions/${encodeURIComponent(sessionId)}/host`, { signal })
export const command = (sessionId, action, extra = {}) =>
  request(`/live/sessions/${encodeURIComponent(sessionId)}/commands`, { method: 'POST', body: { action, ...extra } })
export const report = (sessionId, signal) => request(`/live/sessions/${encodeURIComponent(sessionId)}/report`, { signal })

/** Baixa o relatório em CSV (QZ-40). */
export const downloadReportCSV = (sessionId) => download(`/live/sessions/${encodeURIComponent(sessionId)}/report.csv`, 'quiz.csv')

/** Baixa o quiz em PDF, direto, como a prova (QZ-09). */
export const downloadPDF = (id) => download(`${one(id)}/export.pdf`, 'quiz.pdf')

async function download(path, fallback) {
  const response = await request(path, { raw: true })
  const blob = await response.blob()
  const filename = (response.headers.get('Content-Disposition') ?? '').match(/filename="([^"]+)"/)?.[1] ?? fallback
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}
