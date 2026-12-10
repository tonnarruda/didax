import { ApiError, ErrorCode, apiURL, authFetch, identityHeaders, request } from './client.js'

const tasks = '/fluency-tasks'
const attempts = '/fluency-attempts'

export function listTasks(filters = {}, signal) {
  return request(tasks, { query: filters, signal })
}

export function getTask(id, signal) {
  return request(`${tasks}/${encodeURIComponent(id)}`, { signal })
}

export function createTask(body, signal) {
  return request(tasks, { method: 'POST', body, signal })
}

export function publishTask(id, signal) {
  return request(`${tasks}/${encodeURIComponent(id)}/publish`, { method: 'POST', signal })
}

export function listAttempts(filters = {}, signal) {
  return request(attempts, { query: filters, signal })
}

export function getAttempt(id, signal) {
  return request(`${attempts}/${encodeURIComponent(id)}`, { signal })
}

/**
 * Envia leitura do aluno (áudio obrigatório).
 * @param {string} taskId
 * @param {{ classId?: string, audioBlob: Blob, audioName?: string }} payload
 */
export async function submitAttempt(taskId, payload = {}, signal) {
  if (!payload.audioBlob) {
    throw new ApiError({
      code: ErrorCode.validation,
      message: 'Áudio obrigatório',
      status: 400,
    })
  }
  const form = new FormData()
  if (payload.classId) form.append('class_id', payload.classId)
  form.append('audio', payload.audioBlob, payload.audioName || 'leitura.webm')

  const url = new URL(apiURL(`${tasks}/${encodeURIComponent(taskId)}/attempts`), window.location.origin)
  let response
  try {
    response = await authFetch(url, {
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
  if (!response.ok) {
    let body
    try {
      body = await response.json()
    } catch {
      body = null
    }
    const envelope = body?.error
    throw new ApiError({
      code: envelope?.code ?? ErrorCode.internal,
      message: envelope?.message ?? `HTTP ${response.status}`,
      retryable: envelope?.retryable ?? response.status >= 500,
      details: envelope?.details ?? [],
      status: response.status,
    })
  }
  return response.json()
}

export function audioURL(attemptId) {
  return apiURL(`${attempts}/${encodeURIComponent(attemptId)}/audio`)
}

/** Carrega o áudio autenticado e devolve um object URL para <audio> na tela. */
export async function fetchAudioObjectURL(attemptId, signal) {
  const url = new URL(audioURL(attemptId), window.location.origin)
  let response
  try {
    response = await authFetch(url, { headers: { ...identityHeaders() }, credentials: 'include', signal })
  } catch (cause) {
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }
  if (!response.ok) {
    let body
    try {
      body = await response.json()
    } catch {
      body = null
    }
    const envelope = body?.error
    throw new ApiError({
      code: envelope?.code ?? ErrorCode.internal,
      message: envelope?.message ?? `HTTP ${response.status}`,
      retryable: envelope?.retryable ?? response.status >= 500,
      details: envelope?.details ?? [],
      status: response.status,
    })
  }
  const buffer = await response.arrayBuffer()
  const headerType = (response.headers.get('Content-Type') || '').split(';')[0].trim()
  const type = playableAudioType(headerType, buffer) || 'audio/webm'
  return URL.createObjectURL(new Blob([buffer], { type }))
}

function playableAudioType(headerType, buffer) {
  const bytes = new Uint8Array(buffer)
  if (bytes.length >= 12) {
    const head4 = String.fromCharCode(...bytes.slice(0, 4))
    const wave = String.fromCharCode(...bytes.slice(8, 12))
    if (head4 === 'RIFF' && wave === 'WAVE') return 'audio/wav'
    if (head4 === 'OggS') return 'audio/ogg'
    if (bytes[0] === 0x1a && bytes[1] === 0x45 && bytes[2] === 0xdf && bytes[3] === 0xa3) return 'audio/webm'
  }
  if (headerType.startsWith('audio/')) return headerType
  return ''
}

/* Letramento por professor: acesso próprio e escolha pela escola. */
export function getLetramentoAccess(signal) {
  return request('/fluency/access', { signal })
}

export function getLetramentoTeachers(signal) {
  return request('/fluency/teachers', { signal })
}

export function setLetramentoTeachers(teacherIds, signal) {
  return request('/fluency/teachers', { method: 'PUT', body: { teacher_ids: teacherIds }, signal })
}
