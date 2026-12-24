/**
 * Admin (admin.didaxedu.app): o operador Didax escolhe uma pessoa e usa o app
 * como ela. A sessão do operador e a escolha ficam no sessionStorage, como no
 * backoffice: cada aba tem a sua, e fechar a aba encerra.
 */

const PREFIX = 'didax.admin.'
const OPERATOR = `${PREFIX}operador`
const VIEW = `${PREFIX}visao`

/** Idade a partir da qual o token do operador (30 min) é renovado no uso. */
export const OPERATOR_REFRESH_MS = 5 * 60 * 1000

/** admin.didaxedu.app em produção; admin.localhost no desenvolvimento. */
export function isAdminHost(hostname = '') {
  return ['admin.didaxedu.app', 'admin.localhost'].includes(hostname.toLowerCase())
}

function read(key, storage) {
  try {
    return JSON.parse(storage.getItem(key) ?? 'null')
  } catch {
    return null
  }
}

/** Sessão do operador, ou null se não há ou já venceu. */
export function getOperator(now = Date.now(), storage = sessionStorage) {
  const s = read(OPERATOR, storage)
  return s?.token && Date.parse(s.expiresAt) > now ? s : null
}

export function saveOperator(data, now = Date.now(), storage = sessionStorage) {
  const s = { token: data.access_token, expiresAt: data.expires_at, operator: data.operator, issuedAt: now }
  storage.setItem(OPERATOR, JSON.stringify(s))
  return s
}

export function clearOperator(storage = sessionStorage) {
  storage.removeItem(OPERATOR)
}

export function operatorIsStale(s, now = Date.now()) {
  return now - (s?.issuedAt ?? 0) >= OPERATOR_REFRESH_MS
}

/** Pessoa escolhida: { userId, name, role, schoolId, schoolName }, ou null. */
export function getView(storage = sessionStorage) {
  const v = read(VIEW, storage)
  return v?.userId ? v : null
}

/**
 * Troca a pessoa (null = nenhuma). O resto do sessionStorage é apagado: um
 * rascunho passado entre telas não pode ir de uma escola para outra.
 */
export function saveView(view, storage = sessionStorage) {
  const keep = storage.getItem(OPERATOR)
  storage.clear()
  if (keep) storage.setItem(OPERATOR, keep)
  if (view) storage.setItem(VIEW, JSON.stringify(view))
}

/** Visões na ordem da tela, no plural. */
export const VIEW_ROLES = [
  { role: 'diretor', label: 'Direção' },
  { role: 'coordenador', label: 'Coordenação' },
  { role: 'professor', label: 'Professores' },
  { role: 'aluno', label: 'Alunos' },
  { role: 'responsavel', label: 'Responsáveis' },
]

/** Visões com a quantidade de pessoas que dá para abrir. Desativado não conta. */
export function viewOptions(users = []) {
  return VIEW_ROLES.map((v) => ({ ...v, count: users.filter((u) => u.role === v.role && u.status !== 'disabled').length }))
}

const fold = (s) => String(s ?? '').normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/** Busca sem acento nem maiúscula em qualquer um dos campos. */
export function matches(term, ...fields) {
  const t = fold(term).trim()
  return !t || fields.some((f) => fold(f).includes(t))
}

/** Pessoas da visão escolhida, em ordem alfabética. */
export function peopleOf(users = [], role, term = '') {
  return users
    .filter((u) => u.role === role && u.status !== 'disabled' && matches(term, u.name, u.login, ...(u.classes ?? []).map((c) => c.name)))
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { numeric: true }))
}
