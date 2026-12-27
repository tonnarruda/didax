/**
 * Proteção contra geração duplicada nas ações de IA.
 *
 * Cada tentativa de uma ação de IA leva o cabeçalho Idempotency-Key. Reenviar
 * o mesmo pedido (clique duplo, ou a conexão caiu antes do fim e o professor
 * clicou de novo) reusa a chave, e o servidor devolve o que já gerou, sem
 * chamar a IA nem cobrar de novo. Depois do sucesso a chave é descartada: pedir
 * de novo, de propósito, gera de novo.
 */

export const IDEMPOTENCY_HEADER = 'Idempotency-Key'

/** Rotas que chamam a IA (o servidor protege as mesmas). */
const AI_ROUTES = [
  /\/v1\/lesson-plans\/(generate|clarify)$/,
  /\/v1\/lesson-plans\/[^/]+\/(adaptations|sequence|complete)$/,
  /\/v1\/lesson-plans\/[^/]+\/ai\/[^/]+$/,
  /\/v1\/(questions|assessments|materials|quizzes)\/generate$/,
  /\/v1\/quizzes\/[^/]+\/ai-edit$/,
  /\/v1\/diagnosis\/recovery$/,
  /\/v1\/assessments\/[^/]+\/open-grades\/ai$/,
  /\/v1\/corrections\/[^/]+\/ai\/feedback$/,
  /\/v1\/ai\/threads\/current\/messages$/,
  /\/v1\/literacy\/writing\/prompts\/generate$/,
  /\/v1\/fluency\/materials\/generate$/,
  /\/v1\/fluency\/sessions$/,
]

/** Chave pendente por pedido; some no sucesso ou depois de PENDING_MS. */
const pending = new Map()
const PENDING_MS = 30 * 60 * 1000

export function isAIRoute(pathname) {
  return AI_ROUTES.some((re) => re.test(pathname))
}

function bodyFingerprint(body) {
  if (body === undefined || body === null) return ''
  if (typeof body === 'string') return body
  if (typeof FormData !== 'undefined' && body instanceof FormData) {
    const parts = []
    for (const [name, value] of body.entries()) {
      // Arquivo pelo nome, tamanho e data: ler o conteúdo seria caro.
      parts.push(typeof value === 'string' ? `${name}=${value}` : `${name}=file:${value.name}:${value.size}:${value.lastModified ?? ''}`)
    }
    return parts.join('&')
  }
  try {
    return JSON.stringify(body)
  } catch {
    return String(body)
  }
}

function newKey() {
  if (globalThis.crypto?.randomUUID) return globalThis.crypto.randomUUID()
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`
}

/**
 * Abre (ou retoma) a tentativa de um pedido de IA. Devolve null fora das
 * rotas de IA; senão { key, settle }: key vai no cabeçalho e settle() descarta
 * a chave quando o pedido deu certo.
 *
 * @param {string} method
 * @param {string | URL} url
 * @param {unknown} body corpo como será enviado (objeto, string ou FormData)
 */
export function beginAttempt(method, url, body, now = Date.now()) {
  const m = String(method || 'GET').toUpperCase()
  if (m !== 'POST') return null
  const u = new URL(String(url), 'http://local')
  if (!isAIRoute(u.pathname)) return null
  for (const [fp, entry] of pending) {
    if (now - entry.at > PENDING_MS) pending.delete(fp)
  }
  const fp = `${m} ${u.pathname}${u.search} ${bodyFingerprint(body)}`
  let entry = pending.get(fp)
  if (!entry) {
    entry = { key: newKey(), at: now }
    pending.set(fp, entry)
  }
  const { key } = entry
  return {
    key,
    settle() {
      if (pending.get(fp)?.key === key) pending.delete(fp)
    },
  }
}

/** Respostas em stream esperam o evento final para dar a tentativa por concluída. */
const streamAttempts = new WeakMap()

export function trackStream(response, attempt) {
  if (attempt) streamAttempts.set(response, attempt)
}

export function settleStream(response) {
  streamAttempts.get(response)?.settle()
}
