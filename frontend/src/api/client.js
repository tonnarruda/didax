/**
 * Cliente HTTP do backend Didax.
 *
 * Traduz o envelope de erro do contrato (specs/002-plano-aula/api.md § Erros)
 * em ApiError, para que a UI decida o que fazer olhando `code` e `retryable` em
 * vez de comparar mensagens.
 */

import { isCoordinatorPath, isStudentPath } from '../lib/rolePath.js'
import { forbiddenMessage } from '../lib/errorText.js'
import { MODULE_DISABLED_MESSAGE } from '../lib/modules.js'
import { authHeaders, clearSession, getUser, setSession } from '../lib/session.js'
import { IDEMPOTENCY_HEADER, beginAttempt, trackStream } from './idempotency.js'
import { APP_CLIENT_HEADER, isNativeApp } from '../lib/native/platform.js'
import { clearRefresh, loadRefresh, saveRefresh } from '../lib/native/refreshStore.js'

export { isCoordinatorPath, isStudentPath }

/** Base da API. Em desenvolvimento, o proxy do Vite encaminha /v1 para o backend. */
const BASE_URL = import.meta.env?.VITE_API_URL ?? ''

/**
 * Credenciais das chamadas. No navegador, o cookie de refresh vai junto
 * (mesmo domínio). No app, a API é outra origem e não libera credenciais no
 * CORS: a chamada vai sem cookie e o refresh segue no corpo (refreshStore).
 */
export const FETCH_CREDENTIALS = isNativeApp() ? 'omit' : 'include'

/** Cabeçalhos que só o app manda: a API devolve o refresh no corpo. */
export function clientHeaders() {
  return isNativeApp() ? { [APP_CLIENT_HEADER]: 'app' } : {}
}

/**
 * Guarda o refresh que a API devolveu no corpo (só para o app). Chamado no
 * login, no aceite do convite e a cada refresh, que gira o token.
 */
export async function keepRefresh(data) {
  if (data?.refresh_token) await saveRefresh(data.refresh_token)
}

/** Códigos de erro do contrato. */
export const ErrorCode = {
  validation: 'validation_failed',
  unauthenticated: 'unauthenticated',
  forbidden: 'forbidden',
  notFound: 'not_found',
  conflict: 'conflict',
  versionConflict: 'version_conflict',
  aiUnavailable: 'ai_unavailable',
  aiInvalidOutput: 'ai_invalid_output',
  unsupportedExport: 'unsupported_export_format',
  internal: 'internal',
  rateLimited: 'rate_limited',
  /** A escola não tem créditos de IA para a ação (SPEC-018 CR-08, HTTP 402). */
  aiQuotaExhausted: 'ai_quota_exhausted',
  /** O professor atingiu o teto mensal definido pela coordenação (CR-18, HTTP 402). */
  aiTeacherLimit: 'ai_teacher_limit_reached',
  /**
   * Há saldo, mas menos do que a ação custa (HTTP 402). Não desliga os botões
   * de IA: uma ação mais barata ainda pode caber no saldo.
   */
  aiCreditsInsufficient: 'ai_credits_insufficient',
  /** Recurso de módulo fora do plano da escola (SPEC-022 MD-11, HTTP 403). */
  moduleDisabled: 'module_disabled',
  /** Escola suspensa: vale em qualquer rota, não só no login (MD-16, HTTP 403). */
  schoolSuspended: 'school_suspended',
  /** Não vem do backend: falha de rede antes de haver resposta. */
  offline: 'offline',
}

/** Mensagem da cota esgotada, a mesma do servidor (SPEC-018 CR-08). */
export const AI_QUOTA_MESSAGE = 'A cota de IA da escola acabou este mês. Fale com a coordenação.'

/** Mensagem do teto do professor, a mesma do servidor (SPEC-018 CR-18). */
export const AI_TEACHER_LIMIT_MESSAGE = 'Você atingiu o seu limite mensal de IA. Fale com a coordenação.'

const quotaListeners = new Set()
const creditsListeners = new Set()
const moduleListeners = new Set()

/**
 * Avisa quando alguma chamada voltou com 403 module_disabled. A sessão relê
 * /me: o backoffice desligou o módulo depois do login (MD-31).
 *
 * @param {(module: string) => void} listener
 * @returns {() => void} cancela a inscrição
 */
export function onModuleDisabled(listener) {
  moduleListeners.add(listener)
  return () => moduleListeners.delete(listener)
}

function emitAll(listeners, arg) {
  listeners.forEach((listener) => {
    try {
      listener(arg)
    } catch {
      // um ouvinte com erro não impede os demais
    }
  })
}

/**
 * Avisa quando alguma chamada voltou com a cota de IA esgotada (402). O
 * provider de créditos usa para desativar os botões de IA na hora, sem esperar
 * a próxima consulta de saldo.
 *
 * @param {(code: string) => void} listener recebe o código: cota da escola ou teto do professor
 * @returns {() => void} cancela a inscrição
 */
export function onAIQuotaExhausted(listener) {
  quotaListeners.add(listener)
  return () => quotaListeners.delete(listener)
}

/** Cabeçalho da resposta que cobrou crédito de IA (o servidor marca ao cobrar). */
const CREDITS_CHANGED_HEADER = 'X-Didax-Credits-Changed'

/**
 * Avisa quando uma resposta mexeu no saldo de créditos de IA. O provider de
 * créditos recarrega o saldo na hora: sem isso, o selo do topo só mudava na
 * próxima consulta periódica (até 5 min).
 *
 * @param {() => void} listener
 * @returns {() => void} cancela a inscrição
 */
export function onCreditsChanged(listener) {
  creditsListeners.add(listener)
  return () => creditsListeners.delete(listener)
}

function noticeCredits(response) {
  if (response.ok && response.headers?.get?.(CREDITS_CHANGED_HEADER)) emitAll(creditsListeners)
}

export class ApiError extends Error {
  constructor({ code, message, retryable = false, details = [], status = 0, module = '' }) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.retryable = retryable
    this.details = details
    this.status = status
    this.module = module
    // Ponto único: request(), o SSE do plano e os uploads criam ApiError.
    if (code === ErrorCode.aiQuotaExhausted || code === ErrorCode.aiTeacherLimit) {
      emitAll(quotaListeners, code)
    }
    if (code === ErrorCode.moduleDisabled) {
      emitAll(moduleListeners, module)
      // Responsável cuja escola desligou a Família: o portal inteiro some,
      // volta ao login com o motivo (SPEC-022 MD-15).
      if (module === 'gestao' && getUser()?.role === 'responsavel' && authHeaders().Authorization) {
        clearSession()
        emitSessionLost('guardian_portal_unavailable')
      }
    }
    // Escola suspensa no meio do uso: encerra a sessão e volta ao login com
    // o motivo. No login (sem sessão) o erro só chega à tela de login.
    if (code === ErrorCode.schoolSuspended && authHeaders().Authorization) {
      clearSession()
      emitSessionLost(code)
    }
  }

  /** Mensagem pronta para o professor — sem jargão de HTTP. */
  get userMessage() {
    switch (this.code) {
      case ErrorCode.offline:
        return 'Sem conexão. Verifique sua internet e tente novamente.'
      case ErrorCode.aiUnavailable:
        return 'A IA está temporariamente indisponível. Tente novamente.'
      case ErrorCode.aiInvalidOutput:
        return 'A IA não conseguiu gerar um resultado válido. Tente novamente.'
      case ErrorCode.versionConflict:
        return 'Este plano foi alterado em outro lugar. Recarregue antes de continuar.'
      case ErrorCode.notFound:
        return 'Não encontramos o que você procurava. Ele pode ter sido removido ou você não tem acesso.'
      case ErrorCode.forbidden:
        // O servidor diz o motivo ("só a coordenação reabre um período fechado").
        return forbiddenMessage(this.message)
      case ErrorCode.unauthenticated:
        return 'Sua sessão expirou. Entre novamente.'
      case ErrorCode.internal:
        return 'Algo deu errado do nosso lado. Tente novamente em instantes.'
      case ErrorCode.rateLimited:
        return 'Muitas gerações com IA. Aguarde um instante e tente de novo.'
      case ErrorCode.aiQuotaExhausted:
        return AI_QUOTA_MESSAGE
      case ErrorCode.aiTeacherLimit:
        return AI_TEACHER_LIMIT_MESSAGE
      case ErrorCode.moduleDisabled:
        return MODULE_DISABLED_MESSAGE
      case ErrorCode.schoolSuspended:
        return 'O acesso da sua escola está desativado no momento. Procure a escola.'
      case ErrorCode.aiCreditsInsufficient:
        // O servidor manda o custo e o saldo: "Esta ação custa 8 créditos e você tem 1 crédito disponível."
        return this.message || 'Seus créditos não cobrem o custo desta ação. Fale com a coordenação.'
      default:
        return this.message || 'Não foi possível completar a ação.'
    }
  }
}

let refreshInFlight = null

const sessionLostListeners = new Set()

/**
 * Avisa quando a sessão acabou de vez (refresh recusado pelo servidor). O
 * AuthProvider usa para voltar ao login. Antes o token só era limpo na memória
 * deste módulo: a tela seguia "logada" e cada painel mostrava "Sua sessão
 * expirou" sem caminho de saída (M6).
 *
 * @param {(reason?: string) => void} listener recebe o motivo, quando há (ex.: school_suspended)
 * @returns {() => void} cancela a inscrição
 */
export function onSessionLost(listener) {
  sessionLostListeners.add(listener)
  return () => sessionLostListeners.delete(listener)
}

function emitSessionLost(reason) {
  emitAll(sessionLostListeners, reason)
}

async function rotateRefresh() {
  if (refreshInFlight) return refreshInFlight
  refreshInFlight = (async () => {
    const url = new URL(`${BASE_URL}/v1/auth/refresh`, window.location.origin)
    const init = { method: 'POST', credentials: FETCH_CREDENTIALS, headers: clientHeaders() }
    if (isNativeApp()) {
      const stored = await loadRefresh()
      // App sem refresh guardado: não há sessão para renovar.
      if (!stored) return false
      init.headers = { ...init.headers, 'Content-Type': 'application/json' }
      init.body = JSON.stringify({ refresh_token: stored })
    }
    let response
    try {
      response = await fetch(url, init)
    } catch {
      // Falha de rede não é sessão encerrada: mantém o usuário e deixa a
      // próxima chamada tentar de novo.
      return false
    }
    if (!response.ok) {
      const hadSession = Boolean(authHeaders().Authorization)
      // Escola suspensa (MD-16): o login explica o motivo mesmo no boot.
      const code = await response
        .json()
        .then((body) => body?.error?.code)
        .catch(() => undefined)
      clearSession()
      await clearRefresh()
      if (hadSession || code === ErrorCode.schoolSuspended) emitSessionLost(code)
      return false
    }
    const data = await response.json()
    await keepRefresh(data)
    setSession(data.access_token, data.user)
    return true
  })().finally(() => {
    refreshInFlight = null
  })
  return refreshInFlight
}

/** Tenta renovar a sessão no boot (cookie de refresh). */
export async function tryRefreshSession() {
  return rotateRefresh()
}

/**
 * request faz a chamada e normaliza a resposta.
 *
 * @param {string} path caminho a partir de /v1
 * @param {{method?: string, body?: unknown, query?: Record<string, unknown>,
 *          signal?: AbortSignal, raw?: boolean, auth?: boolean, skipRefresh?: boolean}} [options]
 */
export async function request(path, options = {}) {
  const { method = 'GET', body, query, signal, raw = false, auth = true, skipRefresh = false } = options

  const url = new URL(`${BASE_URL}/v1${path}`, window.location.origin)
  for (const [key, value] of Object.entries(query ?? {})) {
    if (value === undefined || value === null || value === '') continue
    if (Array.isArray(value)) {
      value.forEach((v) => url.searchParams.append(key, String(v)))
    } else {
      url.searchParams.set(key, String(value))
    }
  }

  const headers = { ...clientHeaders(), ...(auth ? authHeaders() : {}) }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  // Ação de IA: a mesma tentativa reenviada não gera nem cobra de novo.
  const attempt = beginAttempt(method, url, body)
  if (attempt) headers[IDEMPOTENCY_HEADER] = attempt.key

  const exec = () =>
    fetch(url, {
      method,
      headers,
      signal,
      credentials: FETCH_CREDENTIALS,
      body: body === undefined ? undefined : JSON.stringify(body),
    })

  let response
  try {
    response = await exec()
  } catch (cause) {
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({
      code: ErrorCode.offline,
      message: 'falha de rede',
      retryable: true,
      status: 0,
    })
  }

  if (response.status === 401 && auth && !skipRefresh) {
    const ok = await rotateRefresh()
    if (ok) {
      const retryHeaders = { ...clientHeaders(), ...authHeaders() }
      if (body !== undefined) retryHeaders['Content-Type'] = 'application/json'
      if (attempt) retryHeaders[IDEMPOTENCY_HEADER] = attempt.key
      try {
        response = await fetch(url, {
          method,
          headers: retryHeaders,
          signal,
          credentials: FETCH_CREDENTIALS,
          body: body === undefined ? undefined : JSON.stringify(body),
        })
      } catch (cause) {
        if (cause?.name === 'AbortError') throw cause
        throw new ApiError({
          code: ErrorCode.offline,
          message: 'falha de rede',
          retryable: true,
          status: 0,
        })
      }
    }
  }

  if (response.ok) attempt?.settle()
  noticeCredits(response)

  if (response.status === 204) return null

  if (!response.ok) throw await toApiError(response)

  if (raw) return response
  return response.json()
}

async function toApiError(response) {
  let payload
  try {
    payload = await response.json()
  } catch {
    payload = null
  }
  const envelope = payload?.error
  return new ApiError({
    code: envelope?.code ?? ErrorCode.internal,
    message: envelope?.message ?? `HTTP ${response.status}`,
    retryable: envelope?.retryable ?? response.status >= 500,
    details: envelope?.details ?? [],
    status: response.status,
    module: envelope?.module ?? '',
  })
}

/**
 * fetch autenticado para o que não passa por request(): uploads (FormData),
 * downloads e impressão. Renova a sessão e repete uma vez no 401, como
 * request() já fazia. Antes estas chamadas falhavam para sempre depois de 15
 * minutos parado, e o aluno perdia a gravação de leitura (M6).
 *
 * @param {string | URL} url
 * @param {RequestInit} [init]
 */
export async function authFetch(url, init = {}) {
  // Ação de IA (upload, stream): a mesma tentativa reenviada não gera nem cobra de novo.
  const attempt = beginAttempt(init.method, url, init.body)
  const extra = attempt ? { [IDEMPOTENCY_HEADER]: attempt.key } : {}
  const run = () =>
    fetch(url, {
      ...init,
      headers: { ...(init.headers ?? {}), ...authHeaders(), ...extra },
      credentials: FETCH_CREDENTIALS,
    })
  let response = await run()
  if (response.status === 401 && (await rotateRefresh())) {
    response = await run()
  }
  noticeCredits(response)
  if (attempt && response.ok) {
    // Stream só conta como sucesso no evento final (readEventStream).
    if ((response.headers.get('Content-Type') ?? '').startsWith('text/event-stream')) trackStream(response, attempt)
    else attempt.settle()
  }
  return response
}

/** Cabeçalhos de identidade (Authorization: Bearer). */
export function identityHeaders() {
  return { ...authHeaders() }
}

/** Base da API, para montar URLs de download. */
export function apiURL(path) {
  return `${BASE_URL}/v1${path}`
}
