import { apiURL, authFetch, request } from './client.js'

const enc = encodeURIComponent

export const listTexts = (grade, signal) => request('/fluency/texts', { query: grade ? { grade } : {}, signal })
export const generateMaterial = (body) => request('/fluency/materials/generate', { method: 'POST', body })
export const createText = (body) => request('/fluency/texts', { method: 'POST', body })
export const cancelSession = (id) => request(`/fluency/sessions/${enc(id)}/cancel`, { method: 'POST', body: {} })
export const publishText = (id, textVersionId) =>
  request(`/fluency/texts/${enc(id)}/publish`, { method: 'POST', body: { text_version_id: textVersionId } })
export const reviseText = (id, body) => request(`/fluency/texts/${enc(id)}`, { method: 'PATCH', body })
export const reprocessSession = (id) => request(`/fluency/sessions/${enc(id)}/reprocess`, { method: 'POST', body: {} })

export const listSessions = (classId, signal) =>
  request('/fluency/sessions', { query: classId ? { class_id: classId } : {}, signal })
export const getSession = (id, signal) => request(`/fluency/sessions/${enc(id)}`, { signal })
export const createSession = (body, idempotencyKey) =>
  request('/fluency/sessions', { method: 'POST', body, headers: { 'Idempotency-Key': idempotencyKey } })
export const uploadUrl = (id) => request(`/fluency/sessions/${enc(id)}/upload-url`, { method: 'POST', body: {} })
export const completeUpload = (id, checksum) =>
  request(`/fluency/sessions/${enc(id)}/complete-upload`, { method: 'POST', body: { checksum } })
export const getReview = (id, signal) => request(`/fluency/sessions/${enc(id)}/review`, { signal })
export const patchReview = (id, body) => request(`/fluency/sessions/${enc(id)}/review`, { method: 'PATCH', body })
export const consolidate = (id) => request(`/fluency/sessions/${enc(id)}/consolidate`, { method: 'POST', body: {} })
export const reviewQueue = (classId, signal) =>
  request('/fluency/review-queue', { query: classId ? { class_id: classId } : {}, signal })
export const getTextVersion = (id, signal) => request(`/fluency/text-versions/${enc(id)}`, { signal })
export const dashboard = (classId, signal) =>
  request('/fluency/dashboard', { query: classId ? { class_id: classId } : {}, signal })
export const studentProgress = (studentId, classId, signal) =>
  request(`/fluency/students/${enc(studentId)}/progress`, { query: { class_id: classId }, signal })
export const getThresholds = (signal) => request('/fluency/thresholds', { signal })
export const publishThresholds = (body) => request('/fluency/thresholds', { method: 'POST', body })

export async function audioBlob(id) {
  const res = await authFetch(apiURL(`/fluency/sessions/${enc(id)}/audio`))
  if (!res.ok) throw new Error('Não foi possível abrir o áudio.')
  return res.blob()
}

export async function sha256Hex(blob) {
  const buf = await blob.arrayBuffer()
  const hash = await crypto.subtle.digest('SHA-256', buf)
  return [...new Uint8Array(hash)].map((b) => b.toString(16).padStart(2, '0')).join('')
}

export async function putAudio(id, blob, ticket) {
  const q = ticket?.signature
    ? `?sig=${enc(ticket.signature)}&exp=${enc(String(Math.floor(new Date(ticket.expires_at).getTime() / 1000)))}&tenant=${enc(ticket.tenant_id || '')}`
    : ''
  const res = await authFetch(apiURL(`/fluency/sessions/${enc(id)}/audio${q}`), {
    method: 'PUT',
    headers: { 'Content-Type': blob.type || 'audio/wav' },
    body: blob,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err?.error?.message || 'Não foi possível enviar o áudio.')
  }
  return res.json()
}
