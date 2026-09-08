import { ApiError, ErrorCode, apiURL, identityHeaders, request } from './client.js'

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

/**
 * Importa scans (foto/PDF) e corrige com IA.
 * @param {{ assessmentId: string, classId: string, files: { file: File, studentId: string, studentName: string }[] }} payload
 */
export async function importScans(payload, signal) {
  const form = new FormData()
  form.append('assessment_id', payload.assessmentId)
  form.append('class_id', payload.classId)
  for (const row of payload.files) {
    form.append('files', row.file, row.file.name)
    form.append('student_ids', row.studentId)
    form.append('student_names', row.studentName)
  }

  const url = new URL(apiURL(`${base}/import`), window.location.origin)
  let response
  try {
    response = await fetch(url, {
      method: 'POST',
      headers: { ...identityHeaders() },
      credentials: 'include',
      body: form,
      signal,
    })
  } catch (cause) {
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }

  let body
  try {
    body = await response.json()
  } catch {
    body = null
  }

  if (!response.ok && response.status !== 422) {
    const envelope = body?.error
    throw new ApiError({
      code: envelope?.code ?? ErrorCode.internal,
      message: envelope?.message ?? `HTTP ${response.status}`,
      retryable: envelope?.retryable ?? response.status >= 500,
      details: envelope?.details ?? [],
      status: response.status,
      userMessage: envelope?.message ?? `HTTP ${response.status}`,
    })
  }

  return {
    items: body?.items ?? [],
    errors: body?.errors ?? [],
  }
}

export function attachmentURL(submissionId, index) {
  return apiURL(`${base}/${encodeURIComponent(submissionId)}/attachments/${encodeURIComponent(index)}`)
}

/** Abre o anexo em nova aba com cabeçalhos de identidade. */
export async function openAttachment(submissionId, index) {
  const response = await fetch(attachmentURL(submissionId, index), {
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
