/**
 * Propostas comerciais do backoffice: conta, textos e conversões. A conta é a
 * mesma do servidor (backend/internal/domain/proposal: Terms.Compute), para a
 * prévia na tela bater com o PDF.
 */
import { FLUENCY_ADDON, MODULE_PACKAGES, maskCNPJ, maskPhone } from './format.js'

/** 1 crédito = US$ 0,009 (domain/credits MicroUSDPerCredit). */
export const MICRO_USD_PER_CREDIT = 9_000
/** Custo máximo de IA aceitável sobre o valor mensal (prd/cobranca-ia.md). */
export const AI_SHARE_LIMIT_PCT = 15
export const DEFAULT_VALIDITY_DAYS = 5 // SPEC-026 PR-01
/** school_id enquanto o operador ainda não escolheu a escola cadastrada. */
export const PICK_SCHOOL = '__pick__'

export const PROPOSAL_STATUS = {
  rascunho: { label: 'Rascunho', tone: 'neutral' },
  enviada: { label: 'Enviada', tone: 'pending' },
  vencida: { label: 'Vencida', tone: 'suspended' },
  aceita: { label: 'Aceita', tone: 'active' },
  recusada: { label: 'Recusada', tone: 'disabled' },
}

/** Situação para mostrar: enviada com a validade passada aparece como vencida. */
export function shownStatus(p) {
  return p.status === 'enviada' && p.expired ? 'vencida' : p.status
}

const brlFmt = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })

/** 270000 → "R$ 2.700,00". */
export function formatBRL(cents) {
  return brlFmt.format((Number(cents) || 0) / 100).replace(/\u00a0/g, ' ')
}

/** "R$ 1.234,5" ou "1234.50" → 123450 centavos; NaN se inválido; '' → 0. */
export function parseBRL(text) {
  let s = String(text ?? '').replace(/R\$|\s/g, '')
  if (s === '') return 0
  if (s.includes(',')) s = s.replace(/\./g, '').replace(',', '.')
  if (!/^\d+(\.\d{0,2})?$/.test(s)) return NaN
  return Math.round(Number(s) * 100)
}

/** 8000 → "80,00" (valor de campo, sem "R$"); 0 → ''. */
export function centsInput(cents) {
  if (!cents) return ''
  return (cents / 100).toLocaleString('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

const int = (v) => {
  const n = Number(String(v ?? '').replace(/\D/g, ''))
  return Number.isFinite(n) ? n : 0
}

export function levelLabel(pkg) {
  return MODULE_PACKAGES.find((p) => p.id === pkg)?.label ?? pkg
}

/** "Gestão + Letramento". */
export function planText(terms) {
  return terms.fluency ? `${levelLabel(terms.package)} + ${FLUENCY_ADDON.label}` : levelLabel(terms.package)
}

/**
 * Conta da proposta. terms com os preços já resolvidos (level_price_cents,
 * letramento_price_cents, brl_per_usd_cents), como volta da API.
 */
export function computeTotals(terms) {
  const teachers = int(terms.teachers)
  const months = int(terms.months)
  const out = { unit_cents: 0, gross_cents: 0, discount_cents: 0, monthly_cents: 0 }
  out.annual_cents = 0
  if (terms.mode === 'valor_fechado' && terms.fixed_period === 'ano') {
    // Por ano: o total sai do valor anual; o mensal é só o equivalente.
    const annual = Math.max(0, Number(terms.fixed_cents) || 0)
    out.annual_cents = annual
    out.monthly_cents = out.gross_cents = Math.round(annual / 12)
  } else if (terms.mode === 'valor_fechado') {
    out.monthly_cents = out.gross_cents = Math.max(0, Number(terms.fixed_cents) || 0)
  } else {
    out.unit_cents = terms.level_price_cents || 0
    out.letramento_cents = terms.fluency ? (terms.letramento_price_cents || 0) * letramentoTeachers(terms) : 0
    out.gross_cents = out.unit_cents * teachers + out.letramento_cents
    out.discount_cents = Math.round((out.gross_cents * Math.min(100, int(terms.discount_pct))) / 100)
    out.monthly_cents = out.gross_cents - out.discount_cents
  }
  out.total_cents = out.annual_cents ? Math.round((out.annual_cents * months) / 12) : out.monthly_cents * months
  out.monthly_credits = teachers * int(terms.credits_per_teacher)
  out.ai_cost_cents = Math.round((out.monthly_credits * MICRO_USD_PER_CREDIT * (terms.brl_per_usd_cents || 0)) / 1e6)
  out.ai_share_pct = out.monthly_cents > 0 ? Math.round((out.ai_cost_cents * 100) / out.monthly_cents) : 0
  return out
}

/** Professores com Letramento; proposta antiga, sem o número, vale para todos. */
export function letramentoTeachers(terms) {
  if (!terms.fluency) return 0
  return int(terms.letramento_teachers) || int(terms.teachers)
}

/** Data AAAA-MM-DD daqui a n dias, no fuso local. */
export function isoInDays(n, from = new Date()) {
  const d = new Date(from.getFullYear(), from.getMonth(), from.getDate() + n)
  const p = (x) => String(x).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

/** "2027-01-15" → "15/01/2027". */
export function dateBR(iso) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso ?? '')
  return m ? `${m[3]}/${m[2]}/${m[1]}` : ''
}

/** Rascunho novo com a franquia da tabela e validade padrão. */
export function emptyDraft(table, today = new Date()) {
  return {
    customer: { school_id: '', name: '', legal_name: '', cnpj: '', city: '', uf: '', contact_name: '', contact_email: '', contact_phone: '' },
    terms: {
      mode: 'por_professor',
      package: 'core',
      fluency: false,
      teachers: '',
      letramento_teachers: '',
      discount_pct: '',
      fixed_value: '',
      fixed_period: 'mes',
      credits_per_teacher: String(table?.credits_per_teacher ?? 100),
      months: '12',
      valid_until: isoInDays(DEFAULT_VALIDITY_DAYS, today),
      notes: '',
    },
  }
}

/** Proposta da API → estado do formulário (textos dos campos). */
export function draftFromProposal(p) {
  const c = p.customer
  const t = p.terms
  return {
    customer: { ...c, cnpj: maskCNPJ(c.cnpj ?? ''), contact_phone: maskPhone(c.contact_phone ?? '') },
    terms: {
      mode: t.mode,
      package: t.package,
      fluency: Boolean(t.fluency),
      teachers: String(t.teachers || ''),
      letramento_teachers: t.fluency ? String(t.letramento_teachers || t.teachers || '') : '',
      discount_pct: t.discount_pct ? String(t.discount_pct) : '',
      fixed_value: centsInput(t.fixed_cents),
      fixed_period: t.fixed_period || 'mes',
      credits_per_teacher: String(t.credits_per_teacher ?? 0),
      months: String(t.months || ''),
      valid_until: t.valid_until ?? '',
      notes: t.notes ?? '',
    },
  }
}

/** Formulário → corpo da API. */
export function proposalPayload(draft) {
  const t = draft.terms
  return {
    customer: { ...draft.customer },
    terms: {
      mode: t.mode,
      package: t.package,
      fluency: t.fluency,
      teachers: int(t.teachers),
      letramento_teachers: t.fluency ? int(t.letramento_teachers) : 0,
      discount_pct: t.mode === 'por_professor' ? int(t.discount_pct) : 0,
      fixed_cents: t.mode === 'valor_fechado' ? parseBRL(t.fixed_value) || 0 : 0,
      fixed_period: t.mode === 'valor_fechado' ? t.fixed_period || 'mes' : '',
      credits_per_teacher: int(t.credits_per_teacher),
      months: int(t.months),
      valid_until: t.valid_until,
      notes: t.notes,
    },
  }
}

/**
 * Termos com preço para a prévia: rascunho usa a tabela atual (é o que o
 * servidor fará ao salvar); proposta enviada usa o preço que guardou.
 */
export function previewTerms(draft, table, saved) {
  const body = proposalPayload(draft).terms
  const frozen = saved && saved.status !== 'rascunho'
  return {
    ...body,
    level_price_cents: frozen ? saved.terms.level_price_cents : (table?.levels?.[body.package] ?? 0),
    letramento_price_cents: frozen ? saved.terms.letramento_price_cents : (table?.letramento ?? 0),
    brl_per_usd_cents: frozen ? saved.terms.brl_per_usd_cents : (table?.brl_per_usd_cents ?? 600),
  }
}

/** Erros do formulário, por campo (mesmas regras do servidor). */
export function validateDraft(draft) {
  const c = draft.customer
  const t = draft.terms
  const e = {}
  if (c.school_id === PICK_SCHOOL) e.school_id = 'Escolha a escola ou mude para “Escola nova”.'
  if (!c.name.trim()) e.name = 'Informe o nome da escola.'
  const cnpj = c.cnpj.replace(/\D/g, '')
  if (cnpj && cnpj.length !== 14) e.cnpj = 'O CNPJ tem 14 dígitos.'
  if (c.contact_email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(c.contact_email.trim())) e.contact_email = 'E-mail inválido.'
  const phone = c.contact_phone.replace(/\D/g, '')
  if (phone && (phone.length < 10 || phone.length > 11)) e.contact_phone = 'Use DDD e número.'
  const teachers = int(t.teachers)
  if (teachers < 1 || teachers > 5000) e.teachers = 'De 1 a 5.000 professores.'
  const lt = int(t.letramento_teachers)
  if (t.fluency && (lt < 1 || lt > teachers)) e.letramento_teachers = teachers ? `De 1 a ${teachers} (o total de professores).` : 'Informe quantos professores têm o Letramento.'
  if (t.mode === 'por_professor' && int(t.discount_pct) > 100) e.discount_pct = 'De 0 a 100%.'
  if (t.mode === 'valor_fechado' && Number.isNaN(parseBRL(t.fixed_value))) e.fixed_value = 'Use um valor como 65.000,00.'
  if (int(t.credits_per_teacher) > 10000) e.credits_per_teacher = 'Até 10.000 créditos.'
  const months = int(t.months)
  if (months < 1 || months > 60) e.months = 'De 1 a 60 meses.'
  if (!/^\d{4}-\d{2}-\d{2}$/.test(t.valid_until)) e.valid_until = 'Escolha a data.'
  if (t.notes.length > 2000) e.notes = 'Até 2.000 caracteres.'
  return e
}

/** Campo do servidor ("terms.teachers") → campo do formulário. */
export function fieldOf(serverField = '') {
  const f = serverField.replace(/^(customer|terms)\./, '')
  return f === 'fixed_value' ? 'fixed_value' : f
}

/** Dados da escola cadastrada para a proposta. */
export function customerFromSchool(s) {
  return {
    school_id: s.id,
    name: s.name ?? '',
    legal_name: s.legal_name ?? '',
    cnpj: maskCNPJ(s.cnpj ?? ''),
    city: s.address?.city ?? '',
    uf: s.address?.uf ?? '',
    contact_name: s.contact?.name ?? '',
    contact_email: s.contact?.email ?? '',
    contact_phone: maskPhone(s.contact?.phone ?? ''),
  }
}

/** Busca por número, escola ou cidade. */
export function filterProposals(list, { text = '', status = '' } = {}) {
  const q = text.trim().toLowerCase()
  return list.filter((p) => {
    if (status && shownStatus(p) !== status) return false
    if (!q) return true
    return [String(p.number).padStart(4, '0'), p.customer.name, p.customer.city].some((v) => String(v ?? '').toLowerCase().includes(q))
  })
}

/** "IA até R$ 360,00 por mês (15% do valor)" e se passou do limite. */
export function aiShare(totals) {
  if (!totals.monthly_credits) return { text: 'Sem franquia de IA.', over: false }
  if (!totals.monthly_cents) return { text: `IA até ${formatBRL(totals.ai_cost_cents)} por mês, sem valor para comparar.`, over: false }
  return {
    text: `IA até ${formatBRL(totals.ai_cost_cents)} por mês: ${totals.ai_share_pct}% do valor`,
    over: totals.ai_share_pct > AI_SHARE_LIMIT_PCT,
  }
}

/** Custo máximo de IA de um professor sobre o preço do nível, em % (tabela). */
export function tableAIShare(priceCents, creditsPerTeacher, brlPerUSDCents) {
  if (!priceCents) return null
  const cost = (creditsPerTeacher * MICRO_USD_PER_CREDIT * brlPerUSDCents) / 1e6
  return Math.round((cost * 100) / priceCents)
}

/**
 * Custo da IA para o Didax na tabela de preços: 1 crédito = US$ 0,009 ×
 * câmbio. O custo por crédito não muda com a quantidade; o por professor sim.
 * null com câmbio inválido.
 */
export function creditCost(creditsPerTeacher, brlPerUSDCents) {
  if (!Number.isFinite(brlPerUSDCents) || brlPerUSDCents <= 0) return null
  const perCredit = (MICRO_USD_PER_CREDIT * brlPerUSDCents) / 1e6 // centavos, pode ter fração
  const credits = Number.isFinite(creditsPerTeacher) && creditsPerTeacher > 0 ? creditsPerTeacher : 0
  return { perCredit, perTeacher: Math.round(perCredit * credits) }
}

const brlFine = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL', minimumFractionDigits: 2, maximumFractionDigits: 4 })

/** Centavos com fração → "R$ 0,1215" (até 4 casas, para o custo por crédito). */
export function formatBRLFine(cents) {
  return brlFine.format((Number(cents) || 0) / 100).replace(/\u00a0/g, ' ')
}
