import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  aiShare,
  creditCost,
  formatBRLFine,
  computeTotals,
  draftFromProposal,
  emptyDraft,
  filterProposals,
  formatBRL,
  isoInDays,
  parseBRL,
  previewTerms,
  proposalPayload,
  shownStatus,
  tableAIShare,
  validateDraft,
} from './proposals.js'

test('parseBRL e formatBRL: vírgula, milhar e "R$"', () => {
  assert.equal(parseBRL('80'), 8000)
  assert.equal(parseBRL('80,5'), 8050)
  assert.equal(parseBRL('R$ 5.416,67'), 541667)
  assert.equal(parseBRL('1234.5'), 123450)
  assert.equal(parseBRL(''), 0)
  assert.ok(Number.isNaN(parseBRL('abc')))
  assert.ok(Number.isNaN(parseBRL('1,234')))
  assert.equal(formatBRL(270000), 'R$ 2.700,00')
})

// Mesmo exemplo do teste do servidor (domain/proposal): R$ 2.700 por mês.
test('computeTotals: por professor com Letramento e desconto, igual ao servidor', () => {
  const t = computeTotals({
    mode: 'por_professor', fluency: true, teachers: 30, discount_pct: 10, months: 12, credits_per_teacher: 100,
    level_price_cents: 8000, letramento_price_cents: 2000, brl_per_usd_cents: 600,
  })
  assert.equal(t.monthly_cents, 270000)
  assert.equal(t.discount_cents, 30000)
  assert.equal(t.total_cents, 3240000)
  assert.equal(t.monthly_credits, 3000)
  // 3.000 créditos × US$ 0,009 × R$ 6 = R$ 162 sobre R$ 2.700 = 6%.
  assert.equal(t.ai_cost_cents, 16200)
  assert.equal(t.ai_share_pct, 6)
})

test('computeTotals: valor fechado ignora preço por professor e desconto', () => {
  const t = computeTotals({ mode: 'valor_fechado', fixed_cents: 541667, teachers: 40, discount_pct: 50, months: 12, level_price_cents: 8000 })
  assert.equal(t.monthly_cents, 541667)
  assert.equal(t.discount_cents, 0)
  assert.equal(t.total_cents, 6500004)
})

test('previewTerms: rascunho usa a tabela atual; enviada, o preço que guardou', () => {
  const table = { levels: { gestao: 12000 }, letramento: 2000, brl_per_usd_cents: 600, credits_per_teacher: 100 }
  const draft = emptyDraft(table)
  draft.terms.package = 'gestao'
  assert.equal(previewTerms(draft, table, null).level_price_cents, 12000)
  const sent = { status: 'enviada', terms: { level_price_cents: 8000, letramento_price_cents: 0, brl_per_usd_cents: 550 } }
  assert.equal(previewTerms(draft, table, sent).level_price_cents, 8000)
  assert.equal(previewTerms(draft, table, sent).brl_per_usd_cents, 550)
})

test('validateDraft: campos obrigatórios e faixas', () => {
  const d = emptyDraft(null)
  d.customer.cnpj = '12.345'
  d.customer.contact_email = 'sem-arroba'
  d.terms.months = '61'
  const e = validateDraft(d)
  assert.deepEqual(Object.keys(e).sort(), ['cnpj', 'contact_email', 'months', 'name', 'teachers'])
  d.customer = { ...d.customer, name: 'Colégio', cnpj: '', contact_email: '' }
  d.terms = { ...d.terms, teachers: '30', months: '12' }
  assert.deepEqual(validateDraft(d), {})
})

test('proposalPayload e draftFromProposal: ida e volta', () => {
  const d = emptyDraft(null)
  d.customer.name = 'Colégio'
  d.terms = { ...d.terms, mode: 'valor_fechado', teachers: '40', fixed_value: '5.416,67', discount_pct: '10' }
  const body = proposalPayload(d)
  assert.equal(body.terms.fixed_cents, 541667)
  assert.equal(body.terms.discount_pct, 0) // desconto só vale por professor
  const back = draftFromProposal({ customer: body.customer, terms: body.terms })
  assert.equal(back.terms.fixed_value, '5.416,67')
  assert.deepEqual(proposalPayload(back), body)
})

test('shownStatus e filterProposals: vencida e busca por número', () => {
  const list = [
    { number: 7, status: 'enviada', expired: true, customer: { name: 'Colégio Sol', city: 'Fortaleza' } },
    { number: 8, status: 'rascunho', expired: false, customer: { name: 'Escola Lua', city: 'Recife' } },
  ]
  assert.equal(shownStatus(list[0]), 'vencida')
  assert.deepEqual(filterProposals(list, { text: '0007' }).map((p) => p.number), [7])
  assert.deepEqual(filterProposals(list, { status: 'vencida' }).map((p) => p.number), [7])
  assert.deepEqual(filterProposals(list, { text: 'recife' }).map((p) => p.number), [8])
})

test('aiShare e tableAIShare: alerta acima de 15%', () => {
  assert.equal(aiShare({ monthly_credits: 3000, monthly_cents: 200000, ai_cost_cents: 36000, ai_share_pct: 18 }).over, true)
  assert.equal(aiShare({ monthly_credits: 0 }).text, 'Sem franquia de IA.')
  // 300 créditos × US$ 0,009 × R$ 6 = R$ 16,20 sobre R$ 108 = 15%.
  assert.equal(tableAIShare(10800, 300, 600), 15)
  assert.equal(tableAIShare(0, 100, 600), null)
})

test('isoInDays: soma dias no calendário', () => {
  assert.equal(isoInDays(15, new Date(2026, 11, 25)), '2027-01-09')
})

test('validateDraft: "Já cadastrada" sem escolher a escola', () => {
  const d = emptyDraft(null)
  d.customer = { ...d.customer, school_id: '__pick__', name: 'X' }
  d.terms.teachers = '3'
  assert.deepEqual(Object.keys(validateDraft(d)), ['school_id'])
})

test('computeTotals: valor fechado por ano, igual ao servidor', () => {
  const t = computeTotals({ mode: 'valor_fechado', fixed_period: 'ano', fixed_cents: 6500000, teachers: 120, months: 12, credits_per_teacher: 0 })
  assert.equal(t.annual_cents, 6500000)
  assert.equal(t.total_cents, 6500000) // sem o R$ 65.000,04 de 5.416,67 × 12
  assert.equal(t.monthly_cents, 541667)
  assert.equal(computeTotals({ mode: 'valor_fechado', fixed_period: 'ano', fixed_cents: 6500000, months: 6 }).total_cents, 3250000)
})

test('proposalPayload: período só no valor fechado', () => {
  const d = emptyDraft(null)
  assert.equal(proposalPayload(d).terms.fixed_period, '')
  d.terms = { ...d.terms, mode: 'valor_fechado', fixed_period: 'ano', fixed_value: '65.000,00' }
  const body = proposalPayload(d)
  assert.equal(body.terms.fixed_period, 'ano')
  assert.equal(body.terms.fixed_cents, 6500000)
  assert.equal(draftFromProposal({ customer: body.customer, terms: body.terms }).terms.fixed_period, 'ano')
})

test('computeTotals: Letramento só para os professores de Português', () => {
  const base = { mode: 'por_professor', fluency: true, teachers: 30, discount_pct: 10, months: 12, credits_per_teacher: 100, level_price_cents: 8000, letramento_price_cents: 2000, brl_per_usd_cents: 600 }
  // 80 × 30 + 20 × 8 = 2.560; 10% = 256 → 2.304 (igual ao servidor).
  const t = computeTotals({ ...base, letramento_teachers: 8 })
  assert.equal(t.letramento_cents, 16000)
  assert.equal(t.monthly_cents, 230400)
  // Proposta antiga, sem o número: todos.
  assert.equal(computeTotals(base).letramento_cents, 60000)
})

test('validateDraft: professores com Letramento entre 1 e o total', () => {
  const d = emptyDraft(null)
  d.customer.name = 'Colégio'
  d.terms = { ...d.terms, teachers: '30', fluency: true, letramento_teachers: '31' }
  assert.deepEqual(Object.keys(validateDraft(d)), ['letramento_teachers'])
  d.terms.letramento_teachers = '8'
  assert.deepEqual(validateDraft(d), {})
  assert.equal(proposalPayload(d).terms.letramento_teachers, 8)
  d.terms.fluency = false
  assert.equal(proposalPayload(d).terms.letramento_teachers, 0)
})

test('creditCost: custo por crédito fixo; por professor cresce com os créditos', () => {
  // US$ 0,009 × R$ 6,00 = R$ 0,054; 100 créditos = R$ 5,40.
  assert.deepEqual(creditCost(100, 600), { perCredit: 5.4, perTeacher: 540 })
  assert.equal(creditCost(250, 600).perCredit, 5.4)
  assert.equal(creditCost(250, 600).perTeacher, 1350)
  // Câmbio quebrado: o crédito fica com fração de centavo.
  assert.equal(formatBRLFine(creditCost(1, 575).perCredit), 'R$ 0,0518')
  assert.equal(creditCost(100, NaN), null)
  assert.equal(creditCost(NaN, 600).perTeacher, 0)
})
