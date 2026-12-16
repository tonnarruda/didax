// Contrato, mensalidades e onboarding da escola no backoffice (SPEC-024, SPEC-026).
// Funções puras: a tela só desenha o que sai daqui.

import { formatUSD } from './format.js'
import { formatBRL, levelLabel, parseBRL } from './proposals.js'

/** Etapas do onboarding (ON-02), na ordem em que a escola passa por elas. */
export const ONBOARDING = {
  aguardando_direcao: { label: 'Aguardando a direção', short: 'Direção', tone: 'warn', step: 1 },
  estrutura: { label: 'Montando turmas', short: 'Turmas', tone: 'warn', step: 2 },
  aguardando_ia: { label: 'Sem plano com IA', short: 'Primeiro plano', tone: 'info', step: 3 },
  em_uso: { label: 'Em uso', short: 'Em uso', tone: 'ok', step: 4 },
}
export const ONBOARDING_ORDER = ['aguardando_direcao', 'estrutura', 'aguardando_ia', 'em_uso']

/** Situação financeira (CT-06). */
export const FINANCE = {
  em_dia: { label: 'Em dia', tone: 'ok' },
  em_atraso: { label: 'Em atraso', tone: 'danger' },
  sem_contrato: { label: 'Sem contrato', tone: 'muted' },
}

/** Situação da mensalidade (SPEC-026 MS-05). "Parcial" é indicador à parte. */
export const CHARGE_STATUS = {
  a_vencer: { label: 'A vencer', tone: 'info' },
  vencida: { label: 'Vencida', tone: 'danger' },
  paga: { label: 'Paga', tone: 'ok' },
  isenta: { label: 'Isenta', tone: 'muted' },
  cancelada: { label: 'Cancelada', tone: 'muted' },
}

/** Campo da escola diferente do contrato (CT-04). */
export const DIVERGENCE_LABEL = {
  vagas: 'Vagas de professor',
  franquia: 'Franquia de IA por mês',
  creditos_por_professor: 'Créditos por professor',
  modulos: 'Módulos',
}

/** "2026-03" → "mar/2026". */
export function monthLabel(period = '') {
  const [y, m] = period.split('-')
  const names = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']
  const i = Number(m) - 1
  return names[i] ? `${names[i]}/${y}` : period
}

/** "2026-03-10" → "10/03/2026". */
export function dateLabel(iso = '') {
  const [y, m, d] = iso.split('-')
  return y && m && d ? `${d}/${m}/${y}` : iso
}

/** "há 3 dias", "hoje", "há 1 dia". */
export function daysLabel(n) {
  if (!n) return 'hoje'
  return n === 1 ? 'há 1 dia' : `há ${n} dias`
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** Valor do contrato com a forma de cobrança ("R$ 2.880,00 por mês"). */
export function contractPrice(c) {
  if (!c) return ''
  if (c.annual_cents > 0) return `${formatBRL(c.annual_cents)} por ano`
  return `${formatBRL(c.monthly_cents)} por mês`
}

/** Linhas do resumo do contrato vigente. */
export function contractFacts(c) {
  if (!c) return []
  return [
    { label: 'Vigência', value: `${dateLabel(c.starts_on)} a ${dateLabel(c.ends_on)}` },
    { label: 'Vagas de professor', value: plural(c.teachers, 'professor', 'professores') },
    { label: 'Créditos de IA', value: `${c.credits_per_teacher} por professor · ${c.franchise.toLocaleString('pt-BR')} por mês` },
    { label: 'Valor', value: contractPrice(c) },
    { label: 'Vencimento', value: `todo dia ${c.billing_day}` },
  ]
}

/** Mês corrente (AAAA-MM) no fuso de Brasília. */
export function currentPeriod(now = new Date()) {
  return todayISO(now).slice(0, 7)
}

/** Mensalidades que ainda recebem pagamento: não canceladas e com saldo, da mais antiga para a mais nova. */
export function payableCharges(charges = []) {
  return charges.filter((ch) => ch.status !== 'cancelada' && ch.balance_cents > 0).sort((a, b) => a.period.localeCompare(b.period) || a.id.localeCompare(b.id))
}

/** Soma dos saldos das mensalidades escolhidas: o máximo que o pagamento aceita (PG-03). */
export function balanceOf(charges = [], ids = []) {
  const set = new Set(ids)
  return charges.reduce((sum, ch) => (set.has(ch.id) && ch.balance_cents > 0 ? sum + ch.balance_cents : sum), 0)
}

/**
 * Validação do pagamento (PG-01, PG-03): data até hoje, valor em reais até o
 * saldo das mensalidades escolhidas, ao menos uma mensalidade. Devolve
 * { body } ou { errors } por campo.
 */
export function paymentForm({ paid_on = '', value = '', note = '', charge_ids = [] } = {}, charges = [], today = todayISO()) {
  const errors = {}
  if (!/^\d{4}-\d{2}-\d{2}$/.test(paid_on)) errors.paid_on = 'Informe a data do pagamento.'
  else if (paid_on > today) errors.paid_on = 'A data do pagamento não pode ser depois de hoje.'
  if (!charge_ids.length) errors.charge_ids = 'Escolha ao menos uma mensalidade.'
  const cents = parseBRL(value)
  const max = balanceOf(charges, charge_ids)
  if (!Number.isFinite(cents) || cents <= 0) errors.value = 'Informe o valor recebido.'
  else if (charge_ids.length && cents > max) errors.value = `O valor passa do que falta nas mensalidades escolhidas: no máximo ${formatBRL(max)}.`
  if (note.length > 200) errors.note = 'Observação longa demais (até 200 caracteres).'
  if (Object.keys(errors).length) return { errors }
  return { body: { paid_on, amount_cents: cents, note: note.trim(), charge_ids } }
}

/** Validação do ajuste (AJ-01, AJ-02): valor até o saldo e motivo obrigatório. */
export function adjustmentForm({ value = '', reason = '' } = {}, charge) {
  const errors = {}
  const cents = parseBRL(value)
  if (!Number.isFinite(cents) || cents <= 0) errors.value = 'Informe o valor do desconto.'
  else if (cents > (charge?.balance_cents ?? 0)) errors.value = `O ajuste não pode passar do que falta na mensalidade: no máximo ${formatBRL(charge?.balance_cents ?? 0)}.`
  if (!reason.trim()) errors.reason = 'Diga o motivo (ex.: piloto, 1º mês grátis).'
  else if (reason.trim().length > 200) errors.reason = 'Motivo longo demais (até 200 caracteres).'
  if (Object.keys(errors).length) return { errors }
  return { body: { amount_cents: cents, reason: reason.trim() } }
}

/** Pagamentos e ajustes que tocam a mensalidade, do mais novo para o mais antigo (TL-04). */
export function chargeHistory(entries = [], chargeId) {
  const out = []
  for (const e of entries) {
    if (e.kind === 'ajuste' && e.charge_id === chargeId) out.push({ ...e, cents: e.amount_cents })
    if (e.kind === 'pagamento') {
      const a = (e.allocations ?? []).find((x) => x.charge_id === chargeId)
      if (a) out.push({ ...e, cents: a.cents, split: (e.allocations ?? []).length > 1 })
    }
  }
  return out
}

/** Meses do "vale a partir de" (ED-01): do mês corrente ao último da vigência. */
export function monthsBetween(from, to) {
  const out = []
  let [y, m] = from.split('-').map(Number)
  const [ty, tm] = to.split('-').map(Number)
  while (y < ty || (y === ty && m <= tm)) {
    out.push(`${y}-${String(m).padStart(2, '0')}`)
    m += 1
    if (m > 12) {
      m = 1
      y += 1
    }
    if (out.length > 61) break
  }
  return out
}

/** Mês seguinte ao dado (AAAA-MM). */
export function nextPeriod(period) {
  const [y, m] = period.split('-').map(Number)
  return m === 12 ? `${y + 1}-01` : `${y}-${String(m + 1).padStart(2, '0')}`
}

/** Frases da prévia da edição (ED-03) a partir do que o servidor devolveu. */
export function editPlanLines(plan, from) {
  if (!plan) return []
  const months = (list) => list.map(monthLabel).join(', ')
  const out = []
  if (plan.update?.length) out.push(`${plural(plan.update.length, 'mensalidade passa', 'mensalidades passam')} a ter o valor novo a partir de ${monthLabel(from)}.`)
  if (plan.kept?.length) out.push(`${months(plan.kept)} ${plan.kept.length === 1 ? 'fica' : 'ficam'} com o valor anterior porque já ${plan.kept.length === 1 ? 'tem' : 'têm'} pagamento ou ajuste.`)
  if (plan.added?.length) out.push(`${plural(plan.added.length, 'mensalidade nova entra', 'mensalidades novas entram')} no fim: ${months(plan.added)}.`)
  if (plan.cancel?.length) out.push(`${months(plan.cancel)} ${plan.cancel.length === 1 ? 'é cancelada' : 'são canceladas'}.`)
  if (plan.blocked?.length) out.push(`Não dá para encurtar: ${months(plan.blocked)} já ${plan.blocked.length === 1 ? 'tem' : 'têm'} pagamento ou ajuste. Estorne antes.`)
  return out
}

/**
 * Encerramento (EN-01..EN-03): data dentro da vigência e motivo; lista o que
 * será cancelado e o que barra (mês com pagamento ou ajuste).
 */
export function endPlan({ ended_on = '', reason = '' } = {}, contract, charges = [], today = todayISO()) {
  const errors = {}
  if (!/^\d{4}-\d{2}-\d{2}$/.test(ended_on)) errors.ended_on = 'Informe a data do encerramento.'
  else if (contract && (ended_on < contract.starts_on || ended_on > contract.ends_on)) errors.ended_on = 'Use uma data dentro da vigência do contrato.'
  else if (ended_on > today) errors.ended_on = 'Encerrar vale a partir de hoje. Para o contrato acabar numa data futura, edite o fim da vigência.'
  if (!reason.trim()) errors.reason = 'Diga o motivo do encerramento.'
  else if (reason.trim().length > 200) errors.reason = 'Motivo longo demais (até 200 caracteres).'
  const month = ended_on.slice(0, 7)
  const later = month ? charges.filter((ch) => contract && ch.contract_id === contract.id && ch.status !== 'cancelada' && ch.period > month) : []
  return {
    errors: Object.keys(errors).length ? errors : null,
    cancel: later.filter((ch) => !ch.moved).map((ch) => ch.period),
    blocked: later.filter((ch) => ch.moved).map((ch) => ch.period),
  }
}

/** Corpo da renovação (RV-02): só o que mudou, com a versão lida e os meses. */
export function renewForm(current, form) {
  const errors = {}
  const int = (v) => (String(v).trim() === '' ? NaN : Number(v))
  const teachers = int(form.teachers)
  const credits = int(form.credits_per_teacher)
  const day = int(form.billing_day)
  const months = int(form.months)
  if (!Number.isInteger(teachers) || teachers < 1 || teachers > CONTRACT_LIMITS.maxTeachers)
    errors.teachers = `Use de 1 a ${CONTRACT_LIMITS.maxTeachers.toLocaleString('pt-BR')} professores.`
  if (!Number.isInteger(credits) || credits < 0 || credits > CONTRACT_LIMITS.maxCredits)
    errors.credits_per_teacher = `Use de 0 a ${CONTRACT_LIMITS.maxCredits.toLocaleString('pt-BR')} créditos.`
  if (!Number.isInteger(day) || day < 1 || day > CONTRACT_LIMITS.maxBillingDay) errors.billing_day = 'Use um dia de 1 a 28.'
  if (!Number.isInteger(months) || months < 1 || months > 60) errors.months = 'Use de 1 a 60 meses.'
  let monthly
  if (current.mode === 'valor_fechado' && !(current.annual_cents > 0)) {
    monthly = parseBRL(form.value)
    if (!Number.isFinite(monthly) || monthly <= 0) errors.value = 'Informe o valor por mês.'
  }
  if (Object.keys(errors).length) return { errors }
  const body = { version: current.version, months }
  if (teachers !== current.teachers) body.teachers = teachers
  if (credits !== current.credits_per_teacher) body.credits_per_teacher = credits
  if (day !== current.billing_day) body.billing_day = day
  if (monthly !== undefined && monthly !== current.monthly_cents) body.monthly_cents = monthly
  return { body }
}

/** Primeiro dia do contrato renovado: o dia seguinte ao fim do atual. */
export function dayAfter(iso) {
  const d = new Date(`${iso}T12:00:00Z`)
  d.setUTCDate(d.getUTCDate() + 1)
  return d.toISOString().slice(0, 10)
}

/** Filtros da lista de escolas por etapa e situação financeira (ON-03). */
export function filterByContract(schools = [], { onboarding = '', finance = '' } = {}) {
  return schools.filter((s) => (!onboarding || s.onboarding === onboarding) && (!finance || (s.finance || 'sem_contrato') === finance))
}

/** Contrato de valor combinado por mês: o valor é digitado, não sai das vagas. */
export function fixedMonthly(c) {
  return c?.mode === 'valor_fechado' && !(c.annual_cents > 0)
}

/** Limites do contrato, iguais aos do backend (domain/contract). */
export const CONTRACT_LIMITS = { maxTeachers: 5000, maxCredits: 10000, maxBillingDay: 28 }

/**
 * Corpo do PUT do contrato: só o que mudou, com a versão lida. Erros por
 * campo, em português. Devolve { body } (null se nada mudou) ou { errors }.
 */
export function contractEdit(current, form) {
  const errors = {}
  const int = (v) => (String(v).trim() === '' ? NaN : Number(v))
  const teachers = int(form.teachers)
  const credits = int(form.credits_per_teacher)
  const day = int(form.billing_day)
  if (!Number.isInteger(teachers) || teachers < 1 || teachers > CONTRACT_LIMITS.maxTeachers)
    errors.teachers = `Use de 1 a ${CONTRACT_LIMITS.maxTeachers.toLocaleString('pt-BR')} professores.`
  if (!Number.isInteger(credits) || credits < 0 || credits > CONTRACT_LIMITS.maxCredits)
    errors.credits_per_teacher = `Use de 0 a ${CONTRACT_LIMITS.maxCredits.toLocaleString('pt-BR')} créditos.`
  if (!Number.isInteger(day) || day < 1 || day > CONTRACT_LIMITS.maxBillingDay) errors.billing_day = 'Use um dia de 1 a 28.'
  if (!/^\d{4}-\d{2}-\d{2}$/.test(form.ends_on ?? '')) errors.ends_on = 'Informe a data de fim.'
  else if (form.ends_on < current.starts_on) errors.ends_on = 'O fim não pode ser antes do início.'
  // Valor combinado por mês: o valor também se edita (SPEC-026 RN-13). Por
  // professor, ele acompanha as vagas.
  let monthly
  if (fixedMonthly(current) && form.value !== undefined) {
    monthly = parseBRL(form.value)
    if (!Number.isFinite(monthly) || monthly <= 0) errors.value = 'Informe o valor por mês.'
  }
  if (Object.keys(errors).length) return { errors }
  const body = { version: current.version }
  if (monthly !== undefined && monthly !== current.monthly_cents) body.monthly_cents = monthly
  if (teachers !== current.teachers) body.teachers = teachers
  if (credits !== current.credits_per_teacher) body.credits_per_teacher = credits
  if (day !== current.billing_day) body.billing_day = day
  if (form.ends_on !== current.ends_on) body.ends_on = form.ends_on
  if ((form.notes ?? '').trim() !== (current.notes ?? '')) body.notes = (form.notes ?? '').trim()
  return { body: Object.keys(body).length > 1 ? body : null }
}

/** O que muda na escola com a edição, para a confirmação (CP-02, CT-05). */
export function contractEditEffects(current, body, teachersInUse = 0) {
  const out = []
  const teachers = body.teachers ?? current.teachers
  const credits = body.credits_per_teacher ?? current.credits_per_teacher
  const before = current.franchise
  const after = teachers * credits
  if (after > before) out.push(`A franquia de IA sobe de ${before.toLocaleString('pt-BR')} para ${after.toLocaleString('pt-BR')} créditos já neste mês.`)
  if (after < before)
    out.push(
      `A franquia de IA cai de ${before.toLocaleString('pt-BR')} para ${after.toLocaleString('pt-BR')} créditos a partir do mês que vem; este mês fica como está.`,
    )
  if (body.teachers !== undefined && teachers < teachersInUse)
    out.push(
      `A escola tem ${plural(teachersInUse, 'professor', 'professores')} ocupando vaga: ninguém é desligado, mas novos convites e reativações ficam bloqueados até sobrar vaga.`,
    )
  if (body.teachers !== undefined && current.mode === 'por_professor' && body.monthly_cents === undefined)
    out.push('O valor mensal é recalculado pelo preço por professor do contrato.')
  return out
}

/** Itens de atenção do backend (PO-01) no formato da lista do Início. */
const ATTENTION = {
  cobranca_vencida: { tone: 'danger', title: (n) => `${n}: mensalidade vencida`, to: (id) => `/escolas/${id}/contrato`, action: 'Ver mensalidades' },
  margem_negativa: { tone: 'danger', title: (n) => `${n}: IA custou mais que o contrato no mês`, to: (id) => `/escolas/${id}/creditos`, action: 'Ver IA' },
  franquia_acabando: { tone: 'warn', title: (n) => `${n}: franquia de IA acabando`, to: (id) => `/escolas/${id}/creditos`, action: 'Ver IA' },
  contrato_vencido: { tone: 'danger', title: (n) => `${n}: contrato vencido`, to: (id) => `/escolas/${id}/contrato`, action: 'Ver contrato' },
  contrato_vencendo: { tone: 'warn', title: (n) => `${n}: contrato vencendo`, to: (id) => `/escolas/${id}/contrato`, action: 'Ver contrato' },
  onboarding_parado: { tone: 'warn', title: (n) => `${n}: onboarding parado`, to: (id) => `/escolas/${id}/usuarios`, action: 'Ver escola' },
}

export function contractAttention(dashboard) {
  const out = []
  for (const a of dashboard?.attention ?? []) {
    const k = ATTENTION[a.kind]
    if (!k) continue
    out.push({
      id: `${a.kind}-${a.school_id}`,
      tone: k.tone,
      title: k.title(a.school_name),
      detail: `${a.detail[0]?.toUpperCase() ?? ''}${a.detail.slice(1)}.`,
      to: k.to(a.school_id),
      action: k.action,
    })
  }
  return out
}

/** Filtro das mensalidades de todas as escolas (Financeiro, TL-06): situação ("parcial" é o indicador), mês e escola. */
export function filterCharges(items = [], { status = '', period = '', school = '' } = {}) {
  const byStatus = (ch) => !status || (status === 'parcial' ? ch.partial : ch.status === status)
  return items.filter((ch) => byStatus(ch) && (!period || ch.period === period) && (!school || ch.school_id === school))
}

/** Escolas que aparecem no Financeiro, por nome, para o filtro. */
export function billingSchools(items = []) {
  const byId = new Map()
  for (const ch of items) if (!byId.has(ch.school_id)) byId.set(ch.school_id, ch.school_name || ch.school_id)
  return [...byId].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
}

/** Valor de uma divergência: número com milhar (2.000); texto ("sem limite") fica como veio. */
export function divergenceValue(v) {
  return /^\d+$/.test(String(v)) ? Number(v).toLocaleString('pt-BR') : String(v)
}

/** Hoje no fuso da escola (AAAA-MM-DD), para a data padrão do pagamento. */
export function todayISO(now = new Date()) {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now)
}

const CHARGE_ORDER = { vencida: 0, a_vencer: 1, paga: 2, isenta: 3 }

/** Ordem do Financeiro: vencidas (mais antiga primeiro), a vencer (vence antes primeiro), pagas e isentas (mais recente primeiro). */
export function sortCharges(items = []) {
  return [...items].sort((a, b) => {
    const oa = CHARGE_ORDER[a.status] ?? 4
    const ob = CHARGE_ORDER[b.status] ?? 4
    if (oa !== ob) return oa - ob
    const settled = a.status === 'paga' || a.status === 'isenta'
    const byDue = settled ? b.due_on.localeCompare(a.due_on) : a.due_on.localeCompare(b.due_on)
    return byDue || (a.school_name ?? '').localeCompare(b.school_name ?? '', 'pt-BR')
  })
}

/**
 * Margem da IA no mês para a aba IA (SPEC-024 EX-03): valor mensal do
 * contrato menos o custo de IA no câmbio do contrato. Null sem contrato.
 */
export function marginFacts(m) {
  if (!m) return null
  const pct = m.revenue_cents > 0 ? Math.round((m.margin_cents / m.revenue_cents) * 100) : null
  return {
    revenue: formatBRL(m.revenue_cents),
    cost: formatBRL(m.cost_cents),
    costSub: `${formatUSD(m.cost_micro_usd)} no câmbio de ${formatBRL(m.brl_per_usd_cents)}`,
    margin: formatBRL(m.margin_cents),
    bad: m.margin_cents < 0,
    marginSub: m.margin_cents < 0 ? 'IA custou mais que o contrato no mês' : pct === null ? '' : `${pct}% do valor do contrato`,
  }
}

/** Formulário vazio do atalho "Cadastrar contrato" (cliente que fechou fora do sistema). */
export function emptyRegisterForm(today) {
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

/**
 * Corpo do POST /schools/{id}/contract a partir do formulário. Devolve
 * { body } ou { errors } por campo, em português. Por professor, o preço sai
 * da tabela no servidor; no valor combinado, o valor é obrigatório.
 */
export function registerContract(form) {
  const errors = {}
  const int = (v) => (String(v ?? '').trim() === '' ? NaN : Number(v))
  const teachers = int(form.teachers)
  const credits = int(form.credits_per_teacher)
  const months = int(form.months)
  const day = int(form.billing_day)
  const fixed = form.mode === 'valor_fechado'
  if (!Number.isInteger(teachers) || teachers < 1 || teachers > CONTRACT_LIMITS.maxTeachers)
    errors.teachers = `Use de 1 a ${CONTRACT_LIMITS.maxTeachers.toLocaleString('pt-BR')} professores.`
  if (!Number.isInteger(credits) || credits < 0 || credits > CONTRACT_LIMITS.maxCredits)
    errors.credits_per_teacher = `Use de 0 a ${CONTRACT_LIMITS.maxCredits.toLocaleString('pt-BR')} créditos.`
  let letramento = 0
  if (form.fluency) {
    letramento = String(form.letramento_teachers ?? '').trim() === '' ? teachers : int(form.letramento_teachers)
    if (!Number.isInteger(letramento) || letramento < 1 || (Number.isInteger(teachers) && letramento > teachers))
      errors.letramento_teachers = 'De 1 até o número de vagas.'
  }
  let cents = 0
  if (fixed) {
    cents = parseBRL(form.value)
    if (!Number.isFinite(cents) || cents <= 0) errors.value = 'Informe o valor combinado.'
  }
  if (!/^\d{4}-\d{2}-\d{2}$/.test(form.starts_on ?? '')) errors.starts_on = 'Informe a data de início.'
  if (!Number.isInteger(months) || months < 1 || months > 60) errors.months = 'Use de 1 a 60 meses.'
  if (!Number.isInteger(day) || day < 1 || day > CONTRACT_LIMITS.maxBillingDay) errors.billing_day = 'Use um dia de 1 a 28.'
  if (Object.keys(errors).length) return { errors }
  return {
    body: {
      terms: {
        mode: form.mode,
        package: form.package,
        fluency: !!form.fluency,
        letramento_teachers: letramento,
        teachers,
        credits_per_teacher: credits,
        fixed_cents: cents,
        fixed_period: fixed ? form.fixed_period : '',
        months,
        notes: (form.notes ?? '').trim(),
      },
      starts_on: form.starts_on,
      billing_day: day,
    },
  }
}

/** Texto da confirmação: o que o contrato grava na escola. */
export function registerSummary(schoolName, body) {
  const t = body.terms
  const franchise = t.teachers * t.credits_per_teacher
  const price =
    t.mode === 'valor_fechado'
      ? `${formatBRL(t.fixed_cents).replace(' ', '\u00a0')} por ${t.fixed_period === 'ano' ? 'ano' : 'mês'}`
      : 'o preço por professor da tabela de preços'
  return `${schoolName} passa a ter ${plural(t.teachers, 'vaga', 'vagas')} de professor, ${t.credits_per_teacher} créditos de IA por professor (${franchise.toLocaleString('pt-BR')} por mês) e ${levelLabel(t.package)}${t.fluency ? ' com Letramento' : ''}, por ${plural(t.months, 'mês', 'meses')}. Cada professor ativo recebe ${t.credits_per_teacher} créditos sem a coordenação precisar liberar. Valor de ${price}, com vencimento no dia ${body.billing_day}, a partir de ${dateLabel(body.starts_on)}. Uma proposta aceita é registrada como origem do contrato.`
}
