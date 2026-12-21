import { apiURL, authFetch, identityHeaders, request } from './client.js'

const base = '/corrections'

export function list(filters = {}, signal) {
  return request(base, { query: filters, signal })
}

export function get(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

/** Prova da submissão (gabarito revelado ao aluno só se corrigida). */
export function getExam(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/exam`, { signal })
}

export function create(submission, signal) {
  return request(base, { method: 'POST', body: submission, signal })
}

export function grade(id, input, signal) {
  return request(`${base}/${encodeURIComponent(id)}/grade`, {
    method: 'POST',
    body: input,
    signal,
  })
}

/** Corrige pelo gabarito (nota 0–10 conforme pesos das questões). */
export function autoGrade(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/auto-grade`, {
    method: 'POST',
    signal,
  })
}

export function suggestFeedback(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/ai/feedback`, {
    method: 'POST',
    signal,
  })
}

export function attachmentURL(submissionId, index) {
  return apiURL(`${base}/${encodeURIComponent(submissionId)}/attachments/${encodeURIComponent(index)}`)
}

/** Abre o anexo em nova aba com cabeçalhos de identidade. */
export async function openAttachment(submissionId, index) {
  const response = await authFetch(attachmentURL(submissionId, index), {
    headers: identityHeaders(),
    credentials: 'include',
  })
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`)
  }
  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  window.open(url, '_blank', 'noopener')
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}
