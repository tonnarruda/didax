import type { School, SchoolProfileInput } from '@/api/schools'

/**
 * Cadastro completo da escola: as mesmas regras de school.Profile.ValidateComplete
 * (backend), para o operador ver o erro antes de enviar. O backend valida de novo
 * e os erros por campo dele usam as mesmas chaves.
 */

export const UFS = ['AC', 'AL', 'AP', 'AM', 'BA', 'CE', 'DF', 'ES', 'GO', 'MA', 'MT', 'MS', 'MG', 'PA', 'PB', 'PR', 'PE', 'PI', 'RJ', 'RN', 'RS', 'RO', 'RR', 'SC', 'SP', 'SE', 'TO']

/** Níveis vendidos (MD-03). O Letramento é vendido à parte (fluency). */
export const PACKAGES = [
  { id: 'core', label: 'DIDAX Core' },
  { id: 'gestao', label: 'DIDAX Gestão' },
]

export const MODULE_LABELS: Record<string, string> = { gestao: 'Gestão', fluencia: 'Letramento' }

export const digits = (s = '') => String(s).replace(/\D/g, '')

export interface ProfileForm {
  id: string
  name: string
  legal_name: string
  cnpj: string
  address: { cep: string; street: string; number: string; complement: string; district: string; city: string; uf: string }
  contact: { name: string; email: string; phone: string }
}

export type ProfileErrors = Record<string, string>

export function emptyProfile(): ProfileForm {
  return {
    id: '',
    name: '',
    legal_name: '',
    cnpj: '',
    address: { cep: '', street: '', number: '', complement: '', district: '', city: '', uf: '' },
    contact: { name: '', email: '', phone: '' },
  }
}

/** ID de escola: "sch_" + minúsculas, números, _ ou -. */
export const validSchoolId = (id = '') => /^sch_[a-z0-9_-]{1,44}$/.test(id)

/** "Colégio São José" → "sch_colegio-sao-jose". */
export function suggestSchoolId(name = ''): string {
  const slug = name
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 44)
    .replace(/-+$/g, '')
  return slug ? `sch_${slug}` : ''
}

export function validCNPJ(value = ''): boolean {
  const d = digits(value)
  if (d.length !== 14 || /^(\d)\1{13}$/.test(d)) return false
  const dv = (weights: number[]) => {
    const sum = weights.reduce((acc, w, i) => acc + Number(d[i]) * w, 0)
    const r = sum % 11
    return r < 2 ? 0 : 11 - r
  }
  return dv([5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2]) === Number(d[12]) && dv([6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2]) === Number(d[13])
}

export function maskCNPJ(value = ''): string {
  return digits(value)
    .slice(0, 14)
    .replace(/^(\d{2})(\d)/, '$1.$2')
    .replace(/^(\d{2})\.(\d{3})(\d)/, '$1.$2.$3')
    .replace(/\.(\d{3})(\d)/, '.$1/$2')
    .replace(/(\d{4})(\d)/, '$1-$2')
}

export const maskCEP = (value = '') => digits(value).slice(0, 8).replace(/^(\d{5})(\d)/, '$1-$2')

export function maskPhone(value = ''): string {
  const d = digits(value).slice(0, 11)
  if (d.length <= 2) return d.length ? `(${d}` : ''
  const rest = d.slice(2)
  const head = `(${d.slice(0, 2)}) `
  if (rest.length <= 4) return head + rest
  if (d.length === 11) return `${head}${rest.slice(0, 5)}-${rest.slice(5)}`
  return `${head}${rest.slice(0, 4)}-${rest.slice(4)}`
}

export function profileFromSchool(s: School): ProfileForm {
  const base = emptyProfile()
  return {
    id: s.id,
    name: s.name ?? '',
    legal_name: s.legal_name ?? '',
    cnpj: maskCNPJ(s.cnpj ?? ''),
    address: { ...base.address, ...s.address, cep: maskCEP(s.address?.cep ?? '') },
    contact: { ...base.contact, ...s.contact, phone: maskPhone(s.contact?.phone ?? '') },
  }
}

export function validateProfile(p: ProfileForm, { requireId = false } = {}): ProfileErrors {
  const e: ProfileErrors = {}
  const req = (key: string, value: string, label: string) => {
    if (!String(value ?? '').trim()) e[key] = `Informe ${label}.`
  }
  if (requireId && !validSchoolId(p.id)) e.id = 'Use sch_ seguido de letras minúsculas, números, _ ou -.'
  req('name', p.name, 'o nome')
  req('legal_name', p.legal_name, 'a razão social')
  if (!validCNPJ(p.cnpj)) e.cnpj = 'CNPJ inválido.'
  if (digits(p.address.cep).length !== 8) e.cep = 'CEP com 8 dígitos.'
  req('street', p.address.street, 'o logradouro')
  req('number', p.address.number, 'o número')
  req('district', p.address.district, 'o bairro')
  req('city', p.address.city, 'a cidade')
  if (!UFS.includes(p.address.uf)) e.uf = 'Escolha a UF.'
  req('contact_name', p.contact.name, 'o nome do responsável')
  if (!/^[^\s@,;]+@[^\s@,;]+$/.test(p.contact.email.trim())) e.contact_email = 'E-mail inválido.'
  const phone = digits(p.contact.phone).length
  if (phone !== 10 && phone !== 11) e.contact_phone = 'Telefone com DDD (10 ou 11 dígitos).'
  return e
}

/** Corpo da API (só dígitos onde o backend espera). */
export function profilePayload(p: ProfileForm): SchoolProfileInput {
  return {
    id: p.id,
    name: p.name.trim(),
    legal_name: p.legal_name.trim(),
    cnpj: digits(p.cnpj),
    address: { ...p.address, cep: digits(p.address.cep), street: p.address.street.trim(), city: p.address.city.trim() },
    contact: { name: p.contact.name.trim(), email: p.contact.email.trim(), phone: digits(p.contact.phone) },
  }
}

/** Erros do servidor (ApiError.details) → mensagens por campo. */
const REASONS: Record<string, string> = {
  required: 'Obrigatório.',
  invalid: 'Valor inválido.',
  too_long: 'Texto longo demais.',
  duplicate: 'Já existe.',
  conflict: 'Já existe.',
}

export function serverErrors(details: { field: string; reason: string }[]): ProfileErrors {
  return Object.fromEntries(details.map((d) => [d.field.replace(/^(address|contact)\./, (_, g: string) => (g === 'contact' ? 'contact_' : '')), REASONS[d.reason] ?? d.reason]))
}

/** Limite inteiro de 0 a 100.000; null se inválido. */
export function parseLimit(text = ''): number | null {
  const t = String(text).trim()
  if (!/^\d{1,6}$/.test(t)) return null
  const n = Number(t)
  return n <= 100000 ? n : null
}
