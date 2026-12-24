/**
 * Admin (admin.didaxedu.app): o operador Didax escolhe a escola e o papel e usa
 * o app assim, sem ser nenhuma pessoa dela. A sessão do operador e a escolha ficam no sessionStorage, como no
 * backoffice: cada aba tem a sua, e fechar a aba encerra.
 */

const PREFIX = 'didax.admin.'
const OPERATOR = `${PREFIX}operador`
const VIEW = `${PREFIX}visao`
const SCHOOL = `${PREFIX}escola`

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

/** Visão aberta: { role, schoolId, schoolName }, ou null. */
export function getView(storage = sessionStorage) {
  const v = read(VIEW, storage)
  return v?.schoolId && VIEW_ROLES.some((r) => r.role === v.role) ? v : null
}

/**
 * Troca a visão (null = página inicial do admin). O resto do sessionStorage é
 * apagado: um rascunho passado entre telas não pode ir de uma escola para outra.
 */
export function saveView(view, storage = sessionStorage) {
  const keep = storage.getItem(OPERATOR)
  storage.clear()
  if (keep) storage.setItem(OPERATOR, keep)
  if (view) storage.setItem(VIEW, JSON.stringify(view))
}

/** Última escola escolhida neste navegador: a próxima entrada já abre nela. */
export function getLastSchool(storage = localStorage) {
  try {
    return storage.getItem(SCHOOL) ?? ''
  } catch {
    return ''
  }
}

export function saveLastSchool(id, storage = localStorage) {
  try {
    storage.setItem(SCHOOL, id)
  } catch {
    // Navegador sem armazenamento: só não lembra na próxima vez.
  }
}

/** Papéis que o admin abre, na ordem da tela. */
export const VIEW_ROLES = [
  { role: 'diretor', label: 'Direção', about: 'Números da escola, evolução das turmas e histórico de alterações.' },
  { role: 'coordenador', label: 'Coordenação', about: 'Aprovação de planos e acompanhamento de turmas e professores.' },
  { role: 'professor', label: 'Professor', about: 'Planos, avaliações e correções de todas as turmas da escola.' },
  { role: 'aluno', label: 'Aluno', about: 'O que foi publicado para as turmas. Só para ver, sem responder.' },
]

export const viewLabel = (role) => VIEW_ROLES.find((v) => v.role === role)?.label ?? ''

const fold = (s) => String(s ?? '').normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/** Escolas da busca (sem acento nem maiúscula; CNPJ com ou sem pontuação), em ordem alfabética. */
export function findSchools(schools = [], term = '') {
  const t = fold(term).trim()
  const digits = t.replace(/[.\-/\s]/g, '')
  const byCnpj = /^\d{3,}$/.test(digits)
  return schools
    .filter((s) => !t || fold(s.name).includes(t) || fold(s.organization_name).includes(t) || (byCnpj && String(s.cnpj ?? '').replace(/\D/g, '').includes(digits)))
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { numeric: true }))
}

/** Escola da página inicial: a última escolhida ou, se só há uma, ela. */
export function startSchool(schools = [], lastId = '') {
  return schools.find((s) => s.id === lastId) ?? (schools.length === 1 ? schools[0] : null)
}

export const isSuspended = (school) => school?.status !== 'active'
