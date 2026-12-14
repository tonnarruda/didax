/**
 * Geração com progresso por SSE (P2.4). A rota responde em text/event-stream
 * quando chamada com ?stream=1; erro de validação, que acontece antes de a IA
 * começar, continua vindo como JSON comum com o status certo.
 */

import { ApiError, ErrorCode, apiURL, authFetch, identityHeaders, FETCH_CREDENTIALS } from './client.js'
import { settleStream } from './idempotency.js'

export function apiErrorFrom(envelope, status) {
  return new ApiError({
    code: envelope?.code ?? ErrorCode.internal,
    message: envelope?.message ?? `HTTP ${status}`,
    retryable: envelope?.retryable ?? status >= 500,
    details: envelope?.details ?? [],
    status,
    userMessage: envelope?.message ?? `HTTP ${status}`,
  })
}

/**
 * Lê o stream: cada "progress" vai para onProgress, o evento `resultEvent`
 * encerra devolvendo o payload, e "error" vira ApiError.
 */
export async function readEventStream(response, resultEvent, onProgress) {
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  for (;;) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    let cut
    while ((cut = buffer.indexOf('\n\n')) >= 0) {
      const raw = buffer.slice(0, cut)
      buffer = buffer.slice(cut + 2)
      let name = 'message'
      let data = ''
      for (const line of raw.split('\n')) {
        if (line.startsWith('event: ')) name = line.slice(7)
        else if (line.startsWith('data: ')) data += line.slice(6)
      }
      const payload = data ? JSON.parse(data) : null
      if (name === 'progress') onProgress?.(payload)
      else if (name === resultEvent) {
        // Chegou o resultado: a tentativa terminou e a chave pode ser descartada.
        settleStream(response)
        return payload
      }
      else if (name === 'error') throw apiErrorFrom(payload?.error, payload?.status ?? 500)
    }
  }
  throw new ApiError({ code: ErrorCode.offline, message: 'a conexão caiu antes do fim da geração', retryable: true, status: 0 })
}

/**
 * POST JSON com ?stream=1. Devolve o payload do evento `resultEvent`, ou o
 * JSON da resposta quando o servidor não abriu o stream.
 */
export async function postWithProgress(path, body, { signal, onProgress, resultEvent = 'result' } = {}) {
  const url = new URL(apiURL(path), window.location.origin)
  url.searchParams.set('stream', '1')
  let response
  try {
    response = await authFetch(url, {
      method: 'POST',
      headers: { ...identityHeaders(), 'Content-Type': 'application/json' },
      credentials: FETCH_CREDENTIALS,
      body: JSON.stringify(body),
      signal,
    })
  } catch (cause) {
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }
  if ((response.headers.get('Content-Type') ?? '').startsWith('text/event-stream')) {
    return readEventStream(response, resultEvent, onProgress)
  }
  let json = null
  try {
    json = await response.json()
  } catch {
    json = null
  }
  if (!response.ok) throw apiErrorFrom(json?.error, response.status)
  return json
}
