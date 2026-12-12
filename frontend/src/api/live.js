/**
 * Quiz ao vivo, lado do celular (SPEC-020 QZ-22, QZ-25, QZ-27) e o stream
 * comum ao telão e ao celular.
 *
 * O jogador não tem sessão do app: recebe um token ao entrar, que vai no
 * cabeçalho X-Didax-Player e só abre a própria partida. O token fica no
 * sessionStorage da aba: recarregar a página volta para a mesma partida.
 */

import { ApiError, ErrorCode, apiURL, authFetch, identityHeaders, tryRefreshSession, FETCH_CREDENTIALS } from './client.js'
import { apiErrorFrom } from './stream.js'
import { blobToDataURL } from './quizzes.js'
import { createSSEParser, reconnectDelay } from '../lib/quiz.js'

export const PLAYER_HEADER = 'X-Didax-Player'
const STORE = 'didax.live'

async function call(path, { method = 'GET', body, token, withAccount = false } = {}) {
  const send = () => {
    const headers = {}
    if (token) headers[PLAYER_HEADER] = token
    if (withAccount) Object.assign(headers, identityHeaders())
    if (body !== undefined) headers['Content-Type'] = 'application/json'
    return fetch(apiURL(path), { method, headers, body: body === undefined ? undefined : JSON.stringify(body), credentials: FETCH_CREDENTIALS })
  }
  let response
  try {
    response = await send()
    // Conta do aluno com o token vencido (15 min): renova pelo cookie e tenta de novo.
    if (response.status === 401 && withAccount && (await tryRefreshSession())) response = await send()
  } catch {
    throw new ApiError({ code: ErrorCode.offline, message: 'Sem conexão. Confira a internet e tente de novo.', retryable: true, status: 0 })
  }
  const json = await response.json().catch(() => null)
  if (!response.ok) throw apiErrorFrom(json?.error, response.status)
  return json
}

/**
 * Entra na sala. withAccount manda a sessão do aluno logado: o jogador fica
 * ligado à conta (apelido = primeiro nome).
 */
export function join(code, nickname, withAccount = false) {
  return call('/live/join', { method: 'POST', body: { code, nickname }, withAccount })
}

export const me = (sessionId, token) => call(`/live/sessions/${encodeURIComponent(sessionId)}/me`, { token })

export const answer = (sessionId, token, question, choice) =>
  call(`/live/sessions/${encodeURIComponent(sessionId)}/answers`, { method: 'POST', body: { question, choice }, token })

export async function playerImage(sessionId, token, imageId) {
  const response = await fetch(apiURL(`/live/sessions/${encodeURIComponent(sessionId)}/images/${encodeURIComponent(imageId)}`), {
    headers: { [PLAYER_HEADER]: token },
  })
  if (!response.ok) return ''
  return blobToDataURL(await response.blob())
}

// ---------------------------------------------------------- token na aba --

export function saveSeat(code, seat) {
  try {
    const all = JSON.parse(sessionStorage.getItem(STORE) || '{}')
    all[code] = seat
    sessionStorage.setItem(STORE, JSON.stringify(all))
  } catch {
    // sessionStorage indisponível (modo privado antigo): só não volta ao recarregar
  }
}

export function loadSeat(code) {
  try {
    return JSON.parse(sessionStorage.getItem(STORE) || '{}')[code] ?? null
  } catch {
    return null
  }
}

export function forgetSeat(code) {
  try {
    const all = JSON.parse(sessionStorage.getItem(STORE) || '{}')
    delete all[code]
    sessionStorage.setItem(STORE, JSON.stringify(all))
  } catch {
    // nada a fazer
  }
}

// ----------------------------------------------------------------- stream --

/**
 * Abre o stream da partida e reconecta sozinho (QZ-27). Cada `snapshot` traz
 * a visão inteira, então reconectar nunca perde nada. Para com a partida
 * encerrada, com erro definitivo (404/403: removido, partida inexistente) ou
 * quando o chamador cancela.
 *
 * @param {string} sessionId
 * @param {{ token?: string, onSnapshot: (v: object) => void, onStatus?: (s: 'live'|'reconnecting') => void, onFatal?: (e: ApiError) => void }} opts
 * @returns {() => void} cancela
 */
export function openStream(sessionId, { token, onSnapshot, onStatus, onFatal }) {
  const controller = new AbortController()
  let attempt = 0
  let stopped = false
  const url = apiURL(`/live/sessions/${encodeURIComponent(sessionId)}/stream`)

  const connect = async () => {
    while (!stopped) {
      let finished = false
      try {
        const response = token
          ? await fetch(url, { headers: { [PLAYER_HEADER]: token }, signal: controller.signal })
          : await authFetch(url, { headers: identityHeaders(), signal: controller.signal })
        if (!response.ok) {
          const json = await response.json().catch(() => null)
          const err = apiErrorFrom(json?.error, response.status)
          if (response.status === 403 || response.status === 404 || response.status === 401) {
            stopped = true
            onFatal?.(err)
            return
          }
          throw err
        }
        attempt = 0
        onStatus?.('live')
        const reader = response.body.getReader()
        const decoder = new TextDecoder()
        const feed = createSSEParser()
        for (;;) {
          const { value, done } = await reader.read()
          if (done) break
          for (const ev of feed(decoder.decode(value, { stream: true }))) {
            if (ev.event === 'snapshot' && ev.data) {
              onSnapshot(ev.data)
              if (ev.data.state === 'finished') finished = true
            } else if (ev.event === 'error') {
              const status = ev.data?.status ?? 500
              if (status === 403 || status === 404) {
                stopped = true
                onFatal?.(apiErrorFrom(ev.data?.error, status))
                return
              }
            }
          }
        }
      } catch (err) {
        if (err?.name === 'AbortError' || stopped) return
      }
      if (finished || stopped) return
      onStatus?.('reconnecting')
      await new Promise((resolve) => setTimeout(resolve, reconnectDelay(attempt++)))
    }
  }
  connect()
  return () => {
    stopped = true
    controller.abort()
  }
}
