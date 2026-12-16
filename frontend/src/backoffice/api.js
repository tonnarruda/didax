/**
 * Cliente do backoffice (SPEC-016). Sessão de operador separada da sessão da
 * escola: outro token, outra audiência, nunca enviado às rotas do app.
 */

import { ACTIVITY_THROTTLE_MS, msUntilExpiry, shouldRefresh } from './session.js'

const BASE_URL = import.meta.env?.VITE_API_URL ?? ''
const STORAGE_KEY = 'didax.backoffice.session'

const listeners = new Set()
let expiryTimer = null
let refreshing = null
let lastActivity = 0
let session = null
save(load(), { notify: false })
watchActivity()

function load() {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw)
    if (!parsed?.token || new Date(parsed.expiresAt) <= new Date()) return null
    return parsed
  } catch {
    return null
  }
}

function save(next, { notify = true } = {}) {
  session = next
  try {
    if (next) sessionStorage.setItem(STORAGE_KEY, JSON.stringify(next))
    else sessionStorage.removeItem(STORAGE_KEY)
  } catch {
    // sem storage: a sessão fica só em memória
  }
  // Token vencido sem renovação (operador parado): volta ao login sozinho,
  // sem esperar a próxima chamada dar 401.
  clearTimeout(expiryTimer)
  if (next) {
    const token = next.token
    expiryTimer = setTimeout(() => session?.token === token && save(null), msUntilExpiry(next))
  }
  if (notify) listeners.forEach((fn) => fn(session))
}

function fromResponse(data) {
  return { token: data.access_token, expiresAt: data.expires_at, operator: data.operator, issuedAt: Date.now() }
}

/**
 * refreshSession troca o token por um novo enquanto o operador usa a tela
 * (BO-02). Uma renovação por vez; 401 encerra a sessão, falha de rede não.
 */
function refreshSession() {
  if (refreshing || !session?.token) return refreshing
  const token = session.token
  refreshing = fetch(`${BASE_URL}/v1/backoffice/auth/refresh`, { method: 'POST', headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' })
    .then(async (res) => {
      if (session?.token !== token) return
      if (res.status === 401) return save(null)
      if (res.ok) save(fromResponse(await res.json()))
    })
    .catch(() => {})
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

/** noteActivity: o operador está usando; renova o token se já tem 5 min. */
function noteActivity() {
  const now = Date.now()
  if (now - lastActivity < ACTIVITY_THROTTLE_MS) return
  lastActivity = now
  if (shouldRefresh(session, now)) refreshSession()
}

function watchActivity() {
  if (typeof window === 'undefined') return
  for (const ev of ['pointerdown', 'pointermove', 'keydown', 'wheel', 'touchstart', 'scroll']) {
    window.addEventListener(ev, noteActivity, { passive: true, capture: true })
  }
}

export function currentOperator() {
  return session?.operator ?? null
}

export function onSessionChange(fn) {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export class BackofficeError extends Error {
  constructor(status, code, message, details = []) {
    super(message)
    this.status = status
    this.code = code
    this.details = details
  }
}

async function call(path, { method = 'GET', body, form, auth = true } = {}) {
  if (auth) noteActivity()
  const headers = {}
  if (auth && session?.token) headers.Authorization = `Bearer ${session.token}`
  let payload
  if (form) payload = form
  else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }
  let res
  try {
    res = await fetch(`${BASE_URL}/v1/backoffice${path}`, { method, headers, body: payload, cache: 'no-store' })
  } catch {
    throw new BackofficeError(0, 'offline', 'Sem conexão com o servidor.')
  }
  if (res.status === 401 && auth) {
    save(null)
    throw new BackofficeError(401, 'unauthenticated', 'Sua sessão expirou. Entre novamente.')
  }
  if (res.status === 204) return null
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    const err = data?.error
    throw new BackofficeError(res.status, err?.code ?? 'internal', err?.message ?? `Erro ${res.status}`, err?.details ?? [])
  }
  return data
}

export async function login(email, password) {
  const data = await call('/auth/login', { method: 'POST', body: { email, password }, auth: false })
  save(fromResponse(data))
  return data.operator
}

export async function logout() {
  try {
    await call('/auth/logout', { method: 'POST' })
  } finally {
    save(null)
  }
}

export const getDashboard = () => call('/dashboard')
export const listSchools = () => call('/schools').then((d) => d.items)
export const getSchool = (id) => call(`/schools/${encodeURIComponent(id)}`)
/** Cria escola com cadastro completo (BO-11). body vem de profilePayload. */
export const createSchool = (body) => call('/schools', { method: 'POST', body })
/** Módulos da escola (SPEC-022 MD-40): lista, versão, pacotes e o que fica oculto. */
export const getSchoolModules = (id) => call(`/schools/${encodeURIComponent(id)}/modules`)
/** body: { modules: [...lista completa], version } — 409 com versão velha. */
export const setSchoolModules = (id, body) => call(`/schools/${encodeURIComponent(id)}/modules`, { method: 'PATCH', body })
/** body: { teacher_limit } — 0 = sem limite (SPEC-022 LP-01). Devolve a aba Módulos. */
export const setTeacherLimit = (id, body) => call(`/schools/${encodeURIComponent(id)}/teacher-limit`, { method: 'PATCH', body })
/** Edita os dados cadastrais; o ID não muda. */
export const updateSchool = (id, body) => call(`/schools/${encodeURIComponent(id)}`, { method: 'PATCH', body })
export const setSchoolStatus = (id, suspend) => call(`/schools/${encodeURIComponent(id)}/${suspend ? 'suspend' : 'activate'}`, { method: 'POST' })
export const listUsers = (id) => call(`/schools/${encodeURIComponent(id)}/users`).then((d) => d.items)
/** Histórico de alterações dos usuários da escola (F0-06). */
export const getSchoolHistory = (id, { group, days }) => {
  const q = new URLSearchParams()
  if (group) q.set('group', group)
  if (days) q.set('days', String(days))
  return call(`/schools/${encodeURIComponent(id)}/history?${q}`).then((d) => d.items)
}
export const listClasses = (id) => call(`/schools/${encodeURIComponent(id)}/classes`).then((d) => d.items)
/** Cadastra uma pessoa na escola e devolve o link de convite (BO-16). */
export const addUser = (schoolId, body) => call(`/schools/${encodeURIComponent(schoolId)}/users`, { method: 'POST', body })
export const issueInvite = (userId) => call(`/users/${encodeURIComponent(userId)}/invite`, { method: 'POST' })
export const setUserStatus = (userId, disable) => call(`/users/${encodeURIComponent(userId)}/${disable ? 'disable' : 'enable'}`, { method: 'POST' })
export const listAudit = (schoolId) => call(`/audit${schoolId ? `?school_id=${encodeURIComponent(schoolId)}` : ''}`).then((d) => d.items)

// Créditos de IA (SPEC-018 F3).
export const getCredits = () => call('/credits')
/** Consumo por escola num mês (AAAA-MM; vazio = mês corrente). */
/** Gastos de IA em reais (aba Gastos): period AAAA-MM, school opcional. */
export function getAISpend(period = '', school = '') {
  const params = new URLSearchParams()
  if (period) params.set('period', period)
  if (school) params.set('school', school)
  const query = params.size ? `?${params}` : ''
  return call(`/ai/spend${query}`)
}
export const getConsumption = (period = '') => call(`/credits/consumption${period ? `?period=${encodeURIComponent(period)}` : ''}`)
/** Tabela de pesos em vigor e histórico de versões (CR-21). */
export const getWeights = () => call('/credits/weights')
/** Grava uma versão nova da tabela: { base_version, weights, note }. 409 se outra foi gravada antes. */
export const saveWeights = (body) => call('/credits/weights', { method: 'POST', body })
export const getCalibration = (months = 3) => call(`/credits/calibration?months=${encodeURIComponent(months)}`)
/** Aporte na Anthropic, em dólar (CR-14). */
export const addTopup = (body) => call('/credits/topups', { method: 'POST', body })
export const addBalanceCheck = (body) => call('/credits/balance-checks', { method: 'POST', body })
export const getSchoolCredits = (id) => call(`/schools/${encodeURIComponent(id)}/credits`)
/** Extrato mensal da escola (CR-13); period AAAA-MM, vazio = mês atual. */
export const getSchoolStatement = (id, period = '') =>
  call(`/schools/${encodeURIComponent(id)}/credits/statement${period ? `?period=${encodeURIComponent(period)}` : ''}`)
/** body: { credits_monthly, credits_mode } (CR-03). */
export const setSchoolCredits = (id, body) => call(`/schools/${encodeURIComponent(id)}/credits`, { method: 'PATCH', body })
/** body: { package?, credits?, reason, note } (CR-10). */
export const grantCredits = (id, body) => call(`/schools/${encodeURIComponent(id)}/credits/grants`, { method: 'POST', body })
/** body: { credits, note } — tira créditos de um pacote (CR-10). */
export const adjustGrant = (id, grantId, body) =>
  call(`/schools/${encodeURIComponent(id)}/credits/grants/${encodeURIComponent(grantId)}/adjust`, { method: 'POST', body })

/** Qualidade da IA (F2-10): aprovação, edição, uso, falha e custo. days: 7, 30 ou 90. */
export const getAIQuality = (days = 30) => call(`/ai-quality?days=${encodeURIComponent(days)}`)

/** Saúde do sistema (F0-07): estado da API e do banco, falhas agrupadas. */
export function getOpsSummary(hours = 24) {
  return call(`/ops/summary?hours=${encodeURIComponent(hours)}`)
}

/** Ocorrências de uma causa de falha. */
export function getOpsEvents(fingerprint, hours = 24) {
  return call(`/ops/events?hours=${encodeURIComponent(hours)}&fingerprint=${encodeURIComponent(fingerprint)}`).then((r) => r.items)
}

/** Uso justo de IA (SPEC-022 UJ-02): custo real do mês por pessoa e escola. */
export const getFairUse = (period = '') => call(`/fair-use${period ? `?period=${encodeURIComponent(period)}` : ''}`)
/** body: { threshold_usd } — limite do alerta em dólar por mês. Devolve a aba. */
export const setFairUseThreshold = (thresholdUSD) => call('/fair-use/threshold', { method: 'PUT', body: { threshold_usd: thresholdUSD } })

/**
 * Baixa um arquivo gerado no servidor (PDF do extrato, PDF da proposta), com
 * o token do operador: o arquivo vem pronto, sem passar pela impressão do
 * navegador, como o PDF do plano de aula.
 */
async function downloadFile(path, fallbackName) {
  noteActivity()
  const headers = session?.token ? { Authorization: `Bearer ${session.token}` } : {}
  let res
  try {
    res = await fetch(`${BASE_URL}/v1/backoffice${path}`, { headers, cache: 'no-store' })
  } catch {
    throw new BackofficeError(0, 'offline', 'Sem conexão com o servidor.')
  }
  if (res.status === 401) {
    save(null)
    throw new BackofficeError(401, 'unauthenticated', 'Sua sessão expirou. Entre novamente.')
  }
  if (!res.ok) {
    const err = (await res.json().catch(() => null))?.error
    throw new BackofficeError(res.status, err?.code ?? 'internal', err?.message ?? `Erro ${res.status} ao gerar o arquivo`)
  }
  const filename = (res.headers.get('Content-Disposition') ?? '').match(/filename="([^"]+)"/)?.[1] ?? fallbackName
  const url = URL.createObjectURL(await res.blob())
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

/** Extrato do mês em PDF (CR-13). */
export function downloadSchoolStatementPDF(id, period = '') {
  const query = period ? `?period=${encodeURIComponent(period)}` : ''
  return downloadFile(`/schools/${encodeURIComponent(id)}/credits/statement/pdf${query}`, `extrato-creditos-ia-${id}.pdf`)
}

/* Letramento por professor: limite do contrato e escolha dos professores. */
export const getSchoolLetramento = (id) => call(`/schools/${encodeURIComponent(id)}/letramento`)
export const setSchoolFluencyLimit = (id, limit) =>
  call(`/schools/${encodeURIComponent(id)}/letramento/limit`, { method: 'PATCH', body: { fluency_limit: limit } })
export const setSchoolLetramentoTeachers = (id, ids) =>
  call(`/schools/${encodeURIComponent(id)}/letramento/teachers`, { method: 'PUT', body: { teacher_ids: ids } })
/** Feature flag da Produção Textual da escola (SPEC-023 D-07); só liga com o Letramento contratado. */
// Concordância professor × IA nas correções publicadas (SPEC-023 OB-03).
export const getSchoolLiteracyAgreement = (id) => call(`/schools/${encodeURIComponent(id)}/letramento/agreement`)
export const setSchoolLiteracyWriting = (id, enabled) => call(`/schools/${encodeURIComponent(id)}/letramento/writing`, { method: 'PATCH', body: { enabled } })

/* Propostas comerciais: tabela de preços e propostas (valores em centavos). */
export const getPriceTable = () => call('/proposals/prices')
export const savePriceTable = (table) => call('/proposals/prices', { method: 'PUT', body: table })
export const listProposals = () => call('/proposals').then((d) => d.proposals)
export const getProposal = (id) => call(`/proposals/${encodeURIComponent(id)}`)
export const createProposal = (body) => call('/proposals', { method: 'POST', body })
export const updateProposal = (id, version, body) => call(`/proposals/${encodeURIComponent(id)}`, { method: 'PUT', body: { ...body, version } })
export const setProposalStatus = (id, version, status) => call(`/proposals/${encodeURIComponent(id)}/status`, { method: 'POST', body: { version, status } })
export const duplicateProposal = (id) => call(`/proposals/${encodeURIComponent(id)}/duplicate`, { method: 'POST' })
export const deleteProposal = (id) => call(`/proposals/${encodeURIComponent(id)}`, { method: 'DELETE' })
export const downloadProposalPDF = (id) => downloadFile(`/proposals/${encodeURIComponent(id)}/pdf`, `proposta-didax-${id}.pdf`)

/** CSV do mês gerado pela API (UJ-03): baixa com o token do operador. */
export async function downloadFairUseCsv(period) {
  const headers = session?.token ? { Authorization: `Bearer ${session.token}` } : {}
  const res = await fetch(`${BASE_URL}/v1/backoffice/fair-use.csv?period=${encodeURIComponent(period)}`, { headers, cache: 'no-store' })
  if (res.status === 401) {
    save(null)
    throw new BackofficeError(401, 'unauthenticated', 'Sua sessão expirou. Entre novamente.')
  }
  if (!res.ok) throw new BackofficeError(res.status, 'internal', `Erro ${res.status} ao baixar o CSV`)
  const url = URL.createObjectURL(await res.blob())
  const a = document.createElement('a')
  a.href = url
  a.download = `uso-de-ia-${period}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

/* Contrato e mensalidades da escola (SPEC-024, SPEC-026). Valores em centavos. */
export const getSchoolContract = (id) => call(`/schools/${encodeURIComponent(id)}/contract`)
/** body: { version, teachers?, credits_per_teacher?, monthly_cents?, ends_on?, billing_day?, notes?, effective_from? } — 409 com versão velha. */
export const updateContract = (id, body) => call(`/schools/${encodeURIComponent(id)}/contract`, { method: 'PUT', body })
/** Atalho "Cadastrar contrato" (cliente que fechou fora do sistema): { terms, starts_on, billing_day }. */
export const registerSchoolContract = (id, body) => call(`/schools/${encodeURIComponent(id)}/contract`, { method: 'POST', body })
/** Aplica a proposta aceita a uma escola: { version, school_id, starts_on?, billing_day? }. */
export const applyProposal = (id, body) => call(`/proposals/${encodeURIComponent(id)}/apply`, { method: 'POST', body })
/** Prévia da edição (SPEC-026 ED-03): { update, kept, added, cancel, blocked } em meses AAAA-MM; não grava. */
export const previewContractEdit = (id, body) => call(`/schools/${encodeURIComponent(id)}/contract?preview=1`, { method: 'PUT', body })
/** Encerramento antes do fim (EN): { version, ended_on, reason }. */
export const endContract = (id, body) => call(`/schools/${encodeURIComponent(id)}/contract/end`, { method: 'POST', body })
/** Renovação (RV): { version, months, teachers?, credits_per_teacher?, billing_day?, monthly_cents? }. */
export const renewContract = (id, body) => call(`/schools/${encodeURIComponent(id)}/contract/renew`, { method: 'POST', body })
const school = (id) => `/schools/${encodeURIComponent(id)}`
/** Prévia da distribuição do pagamento (PG-05): { paid_on, amount_cents, note, charge_ids }. */
export const previewPayment = (schoolId, body) => call(`${school(schoolId)}/payments/preview`, { method: 'POST', body })
/** Pagamento (PG-01): o mesmo corpo da prévia mais ledger_version (409 se outra pessoa lançou antes). */
export const registerPayment = (schoolId, body) => call(`${school(schoolId)}/payments`, { method: 'POST', body })
export const reversePayment = (schoolId, entryId, ledgerVersion) =>
  call(`${school(schoolId)}/payments/${encodeURIComponent(entryId)}/reverse`, { method: 'POST', body: { ledger_version: ledgerVersion } })
/** Desconto ou isenção (AJ-01): { amount_cents, reason, ledger_version }. */
export const addAdjustment = (schoolId, chargeId, body) =>
  call(`${school(schoolId)}/charges/${encodeURIComponent(chargeId)}/adjustments`, { method: 'POST', body })
export const reverseAdjustment = (schoolId, entryId, ledgerVersion) =>
  call(`${school(schoolId)}/adjustments/${encodeURIComponent(entryId)}/reverse`, { method: 'POST', body: { ledger_version: ledgerVersion } })
/** Mensalidades de todas as escolas e totais (SPEC-026 TL-06). */
export const getBilling = () => call('/billing')
/** CSV do extrato (SPEC-024 EX-01); com `person`, só os usos dessa pessoa. */
export function downloadSchoolStatementCSV(id, period = '', person = '') {
  const params = new URLSearchParams()
  if (period) params.set('period', period)
  if (person) params.set('pessoa', person)
  const query = params.size ? `?${params}` : ''
  return downloadFile(`/schools/${encodeURIComponent(id)}/credits/statement.csv${query}`, `extrato-${id}.csv`)
}
