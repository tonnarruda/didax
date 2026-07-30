/**
 * Cliente HTTP do backend Didax.
 *
 * Traduz o envelope de erro do contrato (specs/002-plano-aula/api.md § Erros)
 * em ApiError, para que a UI decida o que fazer olhando `code` e `retryable` em
 * vez de comparar mensagens.
 */

/** Base da API. Em desenvolvimento, o proxy do Vite encaminha /v1 para o backend. */
const BASE_URL = import.meta.env.VITE_API_URL ?? ''

/** Indica se a URL atual é da área do coordenador. */
export function isCoordinatorPath(pathname = typeof window !== 'undefined' ? window.location.pathname : '') {
  return pathname === '/coordenador' || pathname.startsWith('/coordenador/')
}

/**
 * Identidade de desenvolvimento.
 *
 * Em `/coordenador/*` envia papel coordenador; no restante, professor.
 * O backend em AUTH_MODE=dev lê o ator destes cabeçalhos.
 */
export function getDevIdentity(pathname) {
  const tenant = import.meta.env.VITE_DEV_TENANT ?? 'sch_a'
  if (isCoordinatorPath(pathname)) {
    return {
      'X-Didax-User': import.meta.env.VITE_DEV_COORD_USER ?? 'usr_coord',
      'X-Didax-Name': import.meta.env.VITE_DEV_COORD_NAME ?? 'Coord. Célia',
      'X-Didax-Role': 'coordenador',
      'X-Didax-Tenant': tenant,
      'X-Didax-Classes': import.meta.env.VITE_DEV_COORD_CLASSES ?? '',
    }
  }
  return {
    'X-Didax-User': import.meta.env.VITE_DEV_USER ?? 'usr_ana',
    'X-Didax-Name': import.meta.env.VITE_DEV_NAME ?? 'Prof. Ana Silva',
    'X-Didax-Role': import.meta.env.VITE_DEV_ROLE ?? 'professor',
    'X-Didax-Tenant': tenant,
    'X-Didax-Classes': import.meta.env.VITE_DEV_CLASSES ?? 'cls_9a',
  }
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
  /** Não vem do backend: falha de rede antes de haver resposta. */
  offline: 'offline',
}

export class ApiError extends Error {
  constructor({ code, message, retryable = false, details = [], status = 0 }) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.retryable = retryable
    this.details = details
    this.status = status
  }

  /** Mensagem pronta para o professor — sem jargão de HTTP. */
  get userMessage() {
    switch (this.code) {
      case ErrorCode.offline:
        return 'Sem conexão. Verifique sua internet e tente novamente.'
      case ErrorCode.aiUnavailable:
        return 'A IA está temporariamente indisponível. Tente novamente.'
      case ErrorCode.aiInvalidOutput:
        return 'A IA não conseguiu montar um plano válido. Tente novamente.'
      case ErrorCode.versionConflict:
        return 'Este plano foi alterado em outro lugar. Recarregue antes de continuar.'
      case ErrorCode.notFound:
        return 'Não encontramos este plano.'
      case ErrorCode.forbidden:
        return 'Você não tem permissão para isso.'
      case ErrorCode.unauthenticated:
        return 'Sua sessão expirou. Entre novamente.'
      case ErrorCode.internal:
        return 'Algo deu errado do nosso lado. Tente novamente em instantes.'
      default:
        return this.message || 'Não foi possível completar a ação.'
    }
  }
}

/**
 * request faz a chamada e normaliza a resposta.
 *
 * @param {string} path caminho a partir de /v1
 * @param {{method?: string, body?: unknown, query?: Record<string, unknown>,
 *          signal?: AbortSignal, raw?: boolean}} [options]
 */
export async function request(path, options = {}) {
  const { method = 'GET', body, query, signal, raw = false } = options

  const url = new URL(`${BASE_URL}/v1${path}`, window.location.origin)
  for (const [key, value] of Object.entries(query ?? {})) {
    if (value === undefined || value === null || value === '') continue
    if (Array.isArray(value)) {
      value.forEach((v) => url.searchParams.append(key, String(v)))
    } else {
      url.searchParams.set(key, String(value))
    }
  }

  const headers = { ...getDevIdentity() }
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  let response
  try {
    response = await fetch(url, {
      method,
      headers,
      signal,
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch (cause) {
    // AbortError não é falha: é a UI cancelando uma requisição obsoleta.
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({
      code: ErrorCode.offline,
      message: 'falha de rede',
      retryable: true,
      status: 0,
    })
  }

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
  })
}

/** Cabeçalhos de identidade, para downloads que saem do fetch (export). */
export function identityHeaders() {
  return { ...getDevIdentity() }
}

/** Base da API, para montar URLs de download. */
export function apiURL(path) {
  return `${BASE_URL}/v1${path}`
}
