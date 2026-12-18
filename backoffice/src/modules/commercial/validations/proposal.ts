import type { PriceTable, Proposal, ProposalInput } from '../types'
import type { Errors } from './contract'
import { centsInput, isISODate, parseBRL } from './money'

/**
 * Formulário da proposta e da tabela de preços. Os totais (bruto, desconto,
 * mensal, custo de IA) NÃO são calculados aqui: vêm da API ao salvar.
 */

export interface ProposalDraft {
  customer: {
    school_id: string
    name: string
    legal_name: string
    cnpj: string
    city: string
    uf: string
    contact_name: string
    contact_email: string
    contact_phone: string
  }
  terms: {
    mode: 'por_professor' | 'valor_fechado'
    package: string
    fluency: boolean
    teachers: string
    letramento_teachers: string
    discount_pct: string
    fixed_value: string
    fixed_period: 'mes' | 'ano'
    credits_per_teacher: string
    months: string
    valid_until: string
    notes: string
  }
}

const digits = (v: string) => Number(String(v ?? '').replace(/\D/g, '')) || 0

function inDays(n: number, from = new Date()): string {
  const d = new Date(from.getFullYear(), from.getMonth(), from.getDate() + n)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export function emptyDraft(table?: PriceTable | null, today = new Date()): ProposalDraft {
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
      valid_until: inDays(5, today),
      notes: '',
    },
  }
}

export function draftFromProposal(p: Proposal): ProposalDraft {
  const t = p.terms
  return {
    customer: { ...p.customer },
    terms: {
      mode: t.mode,
      package: t.package,
      fluency: !!t.fluency,
      teachers: t.teachers ? String(t.teachers) : '',
      letramento_teachers: t.fluency ? String(t.letramento_teachers || t.teachers || '') : '',
      discount_pct: t.discount_pct ? String(t.discount_pct) : '',
      fixed_value: centsInput(t.fixed_cents),
      fixed_period: t.fixed_period === 'ano' ? 'ano' : 'mes',
      credits_per_teacher: String(t.credits_per_teacher ?? 0),
      months: t.months ? String(t.months) : '',
      valid_until: t.valid_until ?? '',
      notes: t.notes ?? '',
    },
  }
}

export function proposalPayload(d: ProposalDraft): ProposalInput {
  const t = d.terms
  const fixed = t.mode === 'valor_fechado'
  return {
    customer: { ...d.customer, cnpj: d.customer.cnpj.replace(/\D/g, ''), contact_phone: d.customer.contact_phone.replace(/\D/g, '') },
    terms: {
      mode: t.mode,
      package: t.package,
      fluency: t.fluency,
      teachers: digits(t.teachers),
      letramento_teachers: t.fluency ? digits(t.letramento_teachers) : 0,
      discount_pct: fixed ? 0 : digits(t.discount_pct),
      fixed_cents: fixed ? parseBRL(t.fixed_value) || 0 : 0,
      fixed_period: fixed ? t.fixed_period : '',
      credits_per_teacher: digits(t.credits_per_teacher),
      months: digits(t.months),
      valid_until: t.valid_until,
      notes: t.notes,
    },
  }
}

export function validateDraft(d: ProposalDraft): Errors {
  const c = d.customer
  const t = d.terms
  const e: Errors = {}
  if (!c.name.trim()) e.name = 'Informe o nome da escola.'
  const cnpj = c.cnpj.replace(/\D/g, '')
  if (cnpj && cnpj.length !== 14) e.cnpj = 'O CNPJ tem 14 dígitos.'
  if (c.contact_email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(c.contact_email.trim())) e.contact_email = 'E-mail inválido.'
  const phone = c.contact_phone.replace(/\D/g, '')
  if (phone && (phone.length < 10 || phone.length > 11)) e.contact_phone = 'Use DDD e número.'
  const teachers = digits(t.teachers)
  if (teachers < 1 || teachers > 5000) e.teachers = 'De 1 a 5.000 professores.'
  const lt = digits(t.letramento_teachers)
  if (t.fluency && (lt < 1 || lt > teachers)) e.letramento_teachers = 'De 1 até o total de professores.'
  if (t.mode === 'por_professor' && digits(t.discount_pct) > 100) e.discount_pct = 'De 0 a 100%.'
  if (t.mode === 'valor_fechado' && Number.isNaN(parseBRL(t.fixed_value))) e.fixed_value = 'Use um valor como 65.000,00.'
  if (digits(t.credits_per_teacher) > 10000) e.credits_per_teacher = 'Até 10.000 créditos.'
  const months = digits(t.months)
  if (months < 1 || months > 60) e.months = 'De 1 a 60 meses.'
  if (!isISODate(t.valid_until)) e.valid_until = 'Escolha a data.'
  if (t.notes.length > 2000) e.notes = 'Até 2.000 caracteres.'
  return e
}

/** Campo do servidor ("terms.teachers") → campo do formulário. */
export const fieldOf = (serverField = '') => serverField.replace(/^(customer|terms)\./, '').replace(/^fixed_cents$/, 'fixed_value')

export interface PriceForm {
  levels: Record<string, string>
  letramento: string
  credits: string
  rate: string
}

export function priceFormFrom(t: PriceTable, packageIds: string[]): PriceForm {
  return {
    levels: Object.fromEntries(packageIds.map((id) => [id, centsInput(t.levels?.[id] ?? 0)])),
    letramento: centsInput(t.letramento),
    credits: String(t.credits_per_teacher ?? 0),
    rate: centsInput(t.brl_per_usd_cents),
  }
}

export function validatePriceTable(f: PriceForm, version: number): { body?: Omit<PriceTable, 'updated_at'>; errors: Errors } {
  const errors: Errors = {}
  const levels: Record<string, number> = {}
  for (const [id, text] of Object.entries(f.levels)) {
    const v = parseBRL(text)
    if (Number.isNaN(v)) errors[`level_${id}`] = 'Use um valor como 80,00.'
    levels[id] = v
  }
  const letramento = parseBRL(f.letramento)
  if (Number.isNaN(letramento)) errors.letramento = 'Use um valor como 20,00.'
  const credits = Number(f.credits)
  if (!/^\d+$/.test(f.credits) || credits > 10000) errors.credits = 'De 0 a 10.000 créditos.'
  const rate = parseBRL(f.rate)
  if (Number.isNaN(rate) || rate < 100 || rate > 5000) errors.rate = 'De R$ 1,00 a R$ 50,00.'
  if (Object.keys(errors).length) return { errors }
  return { errors, body: { version, levels, letramento, credits_per_teacher: credits, brl_per_usd_cents: rate } }
}
