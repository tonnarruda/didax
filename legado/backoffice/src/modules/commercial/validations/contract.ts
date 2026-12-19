import type { Charge, Contract, ContractEditBody, RegisterContractBody, RenewBody } from '../types'
import { isISODate, isMonth, parseBRL, toInt } from './money'

/**
 * Validação de entrada dos formulários do contrato. São só checagens de
 * preenchimento e formato para dar erro por campo antes de chamar a API; o
 * backend valida tudo de novo e decide (domain/contract).
 */

export type Errors = Record<string, string>
type Result<T> = { body: T; errors?: undefined } | { body?: undefined; errors: Errors }

const LIMITS = { maxTeachers: 5000, maxCredits: 10000, maxBillingDay: 28 }

function checkCommon(errors: Errors, f: { teachers: string; credits_per_teacher: string; billing_day: string }) {
  const teachers = toInt(f.teachers)
  const credits = toInt(f.credits_per_teacher)
  const day = toInt(f.billing_day)
  if (!Number.isInteger(teachers) || teachers < 1 || teachers > LIMITS.maxTeachers) errors.teachers = 'Use de 1 a 5.000 professores.'
  if (!Number.isInteger(credits) || credits < 0 || credits > LIMITS.maxCredits) errors.credits_per_teacher = 'Use de 0 a 10.000 créditos.'
  if (!Number.isInteger(day) || day < 1 || day > LIMITS.maxBillingDay) errors.billing_day = 'Use um dia de 1 a 28.'
  return { teachers, credits, day }
}

/** Contrato com valor digitado por mês (valor fechado mensal). */
export const fixedMonthly = (c: Pick<Contract, 'mode' | 'annual_cents'>) => c.mode === 'valor_fechado' && !(c.annual_cents > 0)

export interface EditForm {
  teachers: string
  credits_per_teacher: string
  billing_day: string
  ends_on: string
  notes: string
  value: string
  effective_from: string
}

export function editFormFrom(c: Contract): EditForm {
  return {
    teachers: String(c.teachers),
    credits_per_teacher: String(c.credits_per_teacher),
    billing_day: String(c.billing_day),
    ends_on: c.ends_on,
    notes: c.notes ?? '',
    value: c.monthly_cents ? (c.monthly_cents / 100).toLocaleString('pt-BR', { minimumFractionDigits: 2 }) : '',
    effective_from: '',
  }
}

/**
 * Corpo do PUT do contrato. A data de vigência (mês a partir do qual vale) é
 * obrigatória (§3.4). Só manda o que mudou; `null` no body quando nada mudou.
 */
export function validateEdit(c: Contract, f: EditForm): Result<ContractEditBody | null> {
  const errors: Errors = {}
  const { teachers, credits, day } = checkCommon(errors, f)
  if (!isISODate(f.ends_on)) errors.ends_on = 'Informe a data de fim.'
  else if (f.ends_on < c.starts_on) errors.ends_on = 'O fim não pode ser antes do início.'
  if (!f.effective_from) errors.effective_from = 'Informe a data de vigência da alteração.'
  else if (!isMonth(f.effective_from)) errors.effective_from = 'Use o formato mês/ano.'
  let monthly: number | undefined
  if (fixedMonthly(c)) {
    monthly = parseBRL(f.value)
    if (!Number.isFinite(monthly) || monthly <= 0) errors.value = 'Informe o valor por mês.'
  }
  if (f.notes.length > 2000) errors.notes = 'Até 2.000 caracteres.'
  if (Object.keys(errors).length) return { errors }
  const body: ContractEditBody = { version: c.version, effective_from: f.effective_from }
  if (teachers !== c.teachers) body.teachers = teachers
  if (credits !== c.credits_per_teacher) body.credits_per_teacher = credits
  if (day !== c.billing_day) body.billing_day = day
  if (f.ends_on !== c.ends_on) body.ends_on = f.ends_on
  if (f.notes.trim() !== (c.notes ?? '')) body.notes = f.notes.trim()
  if (monthly !== undefined && monthly !== c.monthly_cents) body.monthly_cents = monthly
  return { body: Object.keys(body).length > 2 ? body : null }
}

export interface RenewForm {
  months: string
  teachers: string
  credits_per_teacher: string
  billing_day: string
  value: string
  notes: string
}

export function renewFormFrom(c: Contract): RenewForm {
  return { ...editFormFrom(c), months: '12' }
}

export function validateRenew(c: Contract, f: RenewForm): Result<RenewBody> {
  const errors: Errors = {}
  const { teachers, credits, day } = checkCommon(errors, f)
  const months = toInt(f.months)
  if (!Number.isInteger(months) || months < 1 || months > 60) errors.months = 'Use de 1 a 60 meses.'
  let monthly: number | undefined
  if (fixedMonthly(c)) {
    monthly = parseBRL(f.value)
    if (!Number.isFinite(monthly) || monthly <= 0) errors.value = 'Informe o valor por mês.'
  }
  if (Object.keys(errors).length) return { errors }
  const body: RenewBody = { version: c.version, months }
  if (teachers !== c.teachers) body.teachers = teachers
  if (credits !== c.credits_per_teacher) body.credits_per_teacher = credits
  if (day !== c.billing_day) body.billing_day = day
  if (monthly !== undefined && monthly !== c.monthly_cents) body.monthly_cents = monthly
  if (f.notes.trim() !== (c.notes ?? '')) body.notes = f.notes.trim()
  return { body }
}

export function validateEnd(c: Contract, f: { ended_on: string; reason: string }, today: string): Errors {
  const errors: Errors = {}
  if (!isISODate(f.ended_on)) errors.ended_on = 'Informe a data do encerramento.'
  else if (f.ended_on < c.starts_on || f.ended_on > c.ends_on) errors.ended_on = 'Use uma data dentro da vigência do contrato.'
  else if (today && f.ended_on > today) errors.ended_on = 'O encerramento vale até hoje. Para terminar numa data futura, edite o fim da vigência.'
  if (!f.reason.trim()) errors.reason = 'Diga o motivo do encerramento.'
  else if (f.reason.trim().length > 200) errors.reason = 'Até 200 caracteres.'
  return errors
}

export interface PaymentForm {
  paid_on: string
  value: string
  note: string
  charge_ids: string[]
}

/** Só entrada: a distribuição entre as mensalidades vem da prévia do backend. */
export function validatePayment(f: PaymentForm, today: string): Result<{ paid_on: string; amount_cents: number; note: string; charge_ids: string[] }> {
  const errors: Errors = {}
  if (!isISODate(f.paid_on)) errors.paid_on = 'Informe a data do pagamento.'
  else if (today && f.paid_on > today) errors.paid_on = 'A data do pagamento não pode ser depois de hoje.'
  if (!f.charge_ids.length) errors.charge_ids = 'Escolha ao menos uma mensalidade.'
  const cents = parseBRL(f.value)
  if (!Number.isFinite(cents) || cents <= 0) errors.value = 'Informe o valor recebido.'
  if (f.note.length > 200) errors.note = 'Até 200 caracteres.'
  if (Object.keys(errors).length) return { errors }
  return { body: { paid_on: f.paid_on, amount_cents: cents, note: f.note.trim(), charge_ids: f.charge_ids } }
}

export function validateAdjustment(f: { value: string; reason: string }, charge: Charge): Result<{ amount_cents: number; reason: string }> {
  const errors: Errors = {}
  const cents = parseBRL(f.value)
  if (!Number.isFinite(cents) || cents <= 0) errors.value = 'Informe o valor do desconto.'
  else if (cents > charge.balance_cents) errors.value = 'O ajuste não pode passar do que falta na mensalidade.'
  if (!f.reason.trim()) errors.reason = 'Diga o motivo (ex.: piloto, 1º mês grátis).'
  else if (f.reason.trim().length > 200) errors.reason = 'Até 200 caracteres.'
  if (Object.keys(errors).length) return { errors }
  return { body: { amount_cents: cents, reason: f.reason.trim() } }
}

export interface RegisterForm {
  mode: 'por_professor' | 'valor_fechado'
  package: string
  fluency: boolean
  letramento_teachers: string
  teachers: string
  credits_per_teacher: string
  value: string
  fixed_period: 'mes' | 'ano'
  starts_on: string
  months: string
  billing_day: string
  notes: string
}

export function emptyRegisterForm(today: string): RegisterForm {
  return {
    mode: 'valor_fechado',
    package: 'core',
    fluency: false,
    letramento_teachers: '',
    teachers: '',
    credits_per_teacher: '200',
    value: '',
    fixed_period: 'mes',
    starts_on: today,
    months: '12',
    billing_day: '10',
    notes: '',
  }
}

export function validateRegister(f: RegisterForm): Result<RegisterContractBody> {
  const errors: Errors = {}
  const { teachers, credits, day } = checkCommon(errors, f)
  const months = toInt(f.months)
  const fixed = f.mode === 'valor_fechado'
  let letramento = 0
  if (f.fluency) {
    letramento = f.letramento_teachers.trim() === '' ? teachers : toInt(f.letramento_teachers)
    if (!Number.isInteger(letramento) || letramento < 1 || (Number.isInteger(teachers) && letramento > teachers))
      errors.letramento_teachers = 'De 1 até o número de vagas.'
  }
  let cents = 0
  if (fixed) {
    cents = parseBRL(f.value)
    if (!Number.isFinite(cents) || cents <= 0) errors.value = 'Informe o valor combinado.'
  }
  if (!isISODate(f.starts_on)) errors.starts_on = 'Informe a data de início.'
  if (!Number.isInteger(months) || months < 1 || months > 60) errors.months = 'Use de 1 a 60 meses.'
  if (Object.keys(errors).length) return { errors }
  return {
    body: {
      terms: {
        mode: f.mode,
        package: f.package,
        fluency: f.fluency,
        letramento_teachers: letramento,
        teachers,
        credits_per_teacher: credits,
        fixed_cents: cents,
        fixed_period: fixed ? f.fixed_period : '',
        months,
        notes: f.notes.trim(),
      },
      starts_on: f.starts_on,
      billing_day: day,
    },
  }
}
