// Cliente da API (SPEC-005 AR-15, BR-54). Toda chamada passa por aqui.
//
// - base /api/v1 relativa (mesma origem, AR-17); o cookie de refresh vai sozinho;
// - Authorization com o token de acesso, que só vive em memória;
// - X-School-Id da escola ativa em /schools/current/** e /ai/**;
// - 401 → um refresh (compartilhado entre chamadas simultâneas: a SPEC-002
//   FR-14 revoga todas as sessões se um refresh token for reusado) → repete a
//   chamada uma vez; refresh recusado → onSessionExpired;
// - erro sempre como ApiError, com o envelope da SPEC-001 §4.1.

export const API_BASE = '/api/v1'

/** Códigos do envelope de erro (SPEC-001 §4.1) e os do cliente. */
export const ErrorCode = Object.freeze({
  BAD_REQUEST: 'BAD_REQUEST',
  UNPROCESSABLE: 'UNPROCESSABLE',
  UNAUTHENTICATED: 'UNAUTHENTICATED',
  FORBIDDEN: 'FORBIDDEN',
  NOT_FOUND: 'NOT_FOUND',
  CONFLICT: 'CONFLICT',
  PAYMENT_REQUIRED: 'PAYMENT_REQUIRED',
  RATE_LIMITED: 'RATE_LIMITED',
  BAD_GATEWAY: 'BAD_GATEWAY',
  UNAVAILABLE: 'UNAVAILABLE',
  INTERNAL: 'INTERNAL',
  NETWORK: 'NETWORK', // sem resposta do servidor
  ABORTED: 'ABORTED', // cancelada pelo próprio app
})

export class ApiError extends Error {
  constructor({ status, code, message, details = [], retryAfter = 0 }) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
    this.retryAfter = retryAfter // segundos
  }
}

// Rotas que nunca disparam refresh: são a própria sessão.
const NO_REFRESH = [/^\/auth\/login$/, /^\/auth\/refresh$/, /^\/auth\/logout$/, /^\/auth\/invites\//]

/** As rotas que pedem a escola ativa (gateway, SPEC-002 RF-GW-02). */
export function needsSchool(path) {
  return /^\/(schools\/current|ai)(\/|$|\?)/.test(path)
}

/** Monta a query, pulando vazios; arrays viram itens repetidos. */
export function buildQuery(params = {}) {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === '') continue
    for (const item of Array.isArray(v) ? v : [v]) q.append(k, String(item))
  }
  const s = q.toString()
  return s ? `?${s}` : ''
}

async function toApiError(res) {
  let body = null
  try {
    body = await res.json()
  } catch {
    body = null
  }
  const e = body?.error ?? {}
  const retry = Number.parseInt(res.headers.get('Retry-After') ?? '', 10)
  return new ApiError({
    status: res.status,
    code: e.code ?? (res.status >= 500 ? ErrorCode.INTERNAL : ErrorCode.BAD_REQUEST),
    message: e.message ?? 'Algo deu errado. Tente de novo.',
    details: Array.isArray(e.details) ? e.details : [],
    retryAfter: Number.isFinite(retry) ? retry : 0,
  })
}

/**
 * Cria um cliente. fetchImpl injetável nos testes. getToken e getSchoolId leem
 * o estado da sessão; refresh renova o token (e devolve true se deu certo);
 * onSessionExpired avisa que é preciso entrar de novo.
 */
export function createClient({ fetchImpl = (...a) => fetch(...a), getToken, getSchoolId, refresh, onSessionExpired }) {
  let refreshing = null

  function refreshOnce() {
    if (!refreshing) {
      refreshing = Promise.resolve()
        .then(() => refresh())
        .catch(() => false)
        .finally(() => {
          refreshing = null
        })
    }
    return refreshing
  }

  async function send(method, path, { body, query, headers = {}, signal }) {
    const h = new Headers(headers)
    const token = getToken?.()
    if (token) h.set('Authorization', `Bearer ${token}`)
    if (needsSchool(path) && !h.has('X-School-Id')) {
      const school = getSchoolId?.()
      if (school) h.set('X-School-Id', school)
    }
    let payload = body
    if (body !== undefined && !(body instanceof FormData)) {
      h.set('Content-Type', 'application/json')
      payload = JSON.stringify(body)
    }
    let res
    try {
      res = await fetchImpl(API_BASE + path + buildQuery(query), {
        method,
        headers: h,
        body: payload,
        signal,
        credentials: 'same-origin',
      })
    } catch (err) {
      if (err?.name === 'AbortError') throw new ApiError({ status: 0, code: ErrorCode.ABORTED, message: 'Cancelado.' })
      throw new ApiError({
        status: 0,
        code: ErrorCode.NETWORK,
        message: 'Sem conexão com o servidor. Verifique a internet e tente de novo.',
      })
    }
    return res
  }

  async function request(method, path, options = {}) {
    let res = await send(method, path, options)
    if (res.status === 401 && !NO_REFRESH.some((re) => re.test(path))) {
      const ok = await refreshOnce()
      if (!ok) {
        onSessionExpired?.()
        throw await toApiError(res)
      }
      res = await send(method, path, options)
    }
    if (!res.ok) throw await toApiError(res)
    if (options.raw) return res
    if (res.status === 204) return null
    const text = await res.text()
    return text ? JSON.parse(text) : null
  }

  return {
    request,
    get: (path, opts) => request('GET', path, opts),
    post: (path, body, opts) => request('POST', path, { ...opts, body }),
    patch: (path, body, opts) => request('PATCH', path, { ...opts, body }),
    put: (path, body, opts) => request('PUT', path, { ...opts, body }),
    del: (path, opts) => request('DELETE', path, opts),
  }
}
