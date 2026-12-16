import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  emptyRegisterForm,
  registerContract,
  registerSummary,
  chargesSummary,
  contractAttention,
  contractEdit,
  contractEditEffects,
  contractFacts,
  contractPrice,
  dateLabel,
  daysLabel,
  filterByContract,
  filterCharges,
  monthLabel,
  paidError,
  sortCharges,
  todayISO,
  divergenceValue,
  marginFacts,
} from './contracts.js'

const contract = {
  version: 2,
  mode: 'por_professor',
  teachers: 12,
  credits_per_teacher: 200,
  franchise: 2400,
  billing_day: 10,
  starts_on: '2026-01-01',
  ends_on: '2026-12-31',
  monthly_cents: 288000,
  annual_cents: 0,
  notes: '',
}

test('contrato: resumo com vigência, vagas, créditos e valor', () => {
  const facts = contractFacts(contract)
  assert.deepEqual(
    facts.map((f) => f.label),
    ['Vigência', 'Vagas de professor', 'Créditos de IA', 'Valor', 'Vencimento'],
  )
  assert.equal(facts[0].value, '01/01/2026 a 31/12/2026')
  assert.equal(facts[2].value, '200 por professor · 2.400 por mês')
  assert.deepEqual(contractFacts(null), [])
})

test('contrato: valor anual quando fechado por ano', () => {
  assert.match(contractPrice({ ...contract, annual_cents: 1200000 }), /por ano$/)
  assert.match(contractPrice(contract), /por mês$/)
  assert.equal(contractPrice(null), '')
})

test('contrato: edição manda só o que mudou, com a versão', () => {
  const form = { teachers: '10', credits_per_teacher: '200', billing_day: '10', ends_on: '2026-12-31', notes: '' }
  assert.deepEqual(contractEdit(contract, form).body, { version: 2, teachers: 10 })
  assert.equal(contractEdit(contract, { ...form, teachers: '12' }).body, null)
  assert.deepEqual(contractEdit(contract, { ...form, teachers: '12', notes: ' renovado ' }).body, { version: 2, notes: 'renovado' })
})

test('contrato: edição recusa valores fora do limite', () => {
  const bad = contractEdit(contract, { teachers: '0', credits_per_teacher: '10001', billing_day: '29', ends_on: '2025-12-31' }).errors
  assert.deepEqual(Object.keys(bad).sort(), ['billing_day', 'credits_per_teacher', 'ends_on', 'teachers'])
  assert.ok(contractEdit(contract, { teachers: '1.5', credits_per_teacher: '', billing_day: '1', ends_on: '' }).errors.teachers)
})

test('contrato: efeitos da edição (redução no mês seguinte, aumento já, vagas abaixo do ocupado)', () => {
  assert.match(contractEditEffects(contract, { teachers: 10 }, 11).join(' '), /a partir do mês que vem.*ninguém é desligado.*recalculado/)
  assert.match(contractEditEffects(contract, { teachers: 14 }, 11)[0], /já neste mês/)
  assert.deepEqual(contractEditEffects(contract, { notes: 'x' }, 11), [])
})

const charges = [
  { status: 'paga', amount_cents: 100, school_name: 'Escola A' },
  { status: 'vencida', amount_cents: 200, school_name: 'Escola B' },
  { status: 'vencida', amount_cents: 50, school_name: 'Escola A' },
  { status: 'em_aberto', amount_cents: 300, school_name: 'Colégio C' },
]

test('cobranças: soma por situação', () => {
  const s = chargesSummary(charges)
  assert.deepEqual([s.paga, s.vencida, s.em_aberto], [100, 250, 300])
  assert.equal(s.count.vencida, 2)
  assert.equal(chargesSummary().paga, 0)
})

test('cobranças: filtro por situação e escola', () => {
  assert.equal(filterCharges(charges, { status: 'vencida' }).length, 2)
  assert.equal(filterCharges(charges, { text: 'escola a' }).length, 2)
  assert.equal(filterCharges(charges, { status: 'paga', text: 'b' }).length, 0)
})

test('cobranças: pagamento com data, sem futuro, observação curta', () => {
  assert.equal(paidError({ paid_on: '2026-03-04' }, '2026-03-05'), '')
  assert.match(paidError({ paid_on: '' }, '2026-03-05'), /data/)
  assert.match(paidError({ paid_on: '2026-03-06' }, '2026-03-05'), /futuro/)
  assert.match(paidError({ paid_on: '2026-03-04', note: 'x'.repeat(201) }, '2026-03-05'), /longa/)
})

test('hoje no fuso de Brasília', () => {
  assert.equal(todayISO(new Date('2026-03-05T02:00:00Z')), '2026-03-04')
})

test('lista: filtro por etapa e situação financeira', () => {
  const schools = [
    { id: 'a', onboarding: 'em_uso', finance: 'em_dia' },
    { id: 'b', onboarding: 'estrutura', finance: 'em_atraso' },
    { id: 'c', onboarding: 'estrutura', finance: '' },
  ]
  assert.deepEqual(
    filterByContract(schools, { onboarding: 'estrutura' }).map((s) => s.id),
    ['b', 'c'],
  )
  assert.deepEqual(
    filterByContract(schools, { finance: 'sem_contrato' }).map((s) => s.id),
    ['c'],
  )
  assert.equal(filterByContract(schools, {}).length, 3)
})

test('painel: itens de atenção do backend viram itens do Início', () => {
  const items = contractAttention({
    attention: [
      { school_id: 'sch_a', school_name: 'Escola A', kind: 'cobranca_vencida', detail: 'R$ 10,00 vencido em aberto' },
      { school_id: 'sch_b', school_name: 'Escola B', kind: 'desconhecido', detail: 'x' },
    ],
  })
  assert.deepEqual(items, [
    {
      id: 'cobranca_vencida-sch_a',
      tone: 'danger',
      title: 'Escola A: cobrança vencida',
      detail: 'R$ 10,00 vencido em aberto.',
      to: '/escolas/sch_a/contrato',
      action: 'Ver cobranças',
    },
  ])
  assert.deepEqual(contractAttention(null), [])
})

test('rótulos de data e mês', () => {
  assert.equal(monthLabel('2026-03'), 'mar/2026')
  assert.equal(dateLabel('2026-03-10'), '10/03/2026')
  assert.equal(daysLabel(0), 'hoje')
  assert.equal(daysLabel(1), 'há 1 dia')
  assert.equal(daysLabel(9), 'há 9 dias')
})

test('Financeiro: vencidas primeiro, depois em aberto, depois pagas (mais recente primeiro)', () => {
  const list = [
    { id: 'p1', status: 'paga', due_on: '2026-01-10' },
    { id: 'a1', status: 'em_aberto', due_on: '2026-03-10' },
    { id: 'v2', status: 'vencida', due_on: '2026-02-10', school_name: 'B' },
    { id: 'p2', status: 'paga', due_on: '2026-02-10' },
    { id: 'v1', status: 'vencida', due_on: '2026-01-10' },
    { id: 'v3', status: 'vencida', due_on: '2026-02-10', school_name: 'A' },
  ]
  assert.deepEqual(
    sortCharges(list).map((c) => c.id),
    ['v1', 'v3', 'v2', 'a1', 'p2', 'p1'],
  )
})

test('divergenceValue formata número e mantém texto', () => {
  assert.equal(divergenceValue('2000'), '2.000')
  assert.equal(divergenceValue('998'), '998')
  assert.equal(divergenceValue('sem limite'), 'sem limite')
})

test('marginFacts: margem positiva, negativa e sem contrato', () => {
  const ok = marginFacts({ revenue_cents: 192_000, cost_micro_usd: 2_000_000, cost_cents: 1_200, margin_cents: 190_800, brl_per_usd_cents: 600 })
  assert.equal(ok.revenue, 'R$ 1.920,00')
  assert.equal(ok.cost, 'R$ 12,00')
  assert.equal(ok.costSub, 'US$ 2,00 no câmbio de R$ 6,00')
  assert.equal(ok.margin, 'R$ 1.908,00')
  assert.equal(ok.bad, false)
  assert.equal(ok.marginSub, '99% do valor do contrato')
  const bad = marginFacts({ revenue_cents: 1_000, cost_micro_usd: 5_000_000, cost_cents: 3_000, margin_cents: -2_000, brl_per_usd_cents: 600 })
  assert.equal(bad.bad, true)
  assert.equal(bad.margin, '-R$ 20,00')
  assert.equal(bad.marginSub, 'IA custou mais que o contrato no mês')
  assert.equal(marginFacts(null), null)
})

test('registerContract: valida e monta o corpo do atalho', () => {
  const base = { ...emptyRegisterForm('2026-03-01'), teachers: '8', value: '1.500,00' }
  const { body } = registerContract(base)
  assert.deepEqual(body, {
    terms: {
      mode: 'valor_fechado',
      package: 'core',
      fluency: false,
      letramento_teachers: 0,
      teachers: 8,
      credits_per_teacher: 200,
      fixed_cents: 150000,
      fixed_period: 'mes',
      months: 12,
      notes: '',
    },
    starts_on: '2026-03-01',
    billing_day: 10,
  })
  assert.equal(registerContract({ ...base, fluency: true }).body.terms.letramento_teachers, 8, 'Letramento vazio = todos')
  assert.ok(registerContract({ ...base, fluency: true, letramento_teachers: '9' }).errors.letramento_teachers)
  assert.ok(registerContract({ ...base, value: '' }).errors.value)
  assert.equal(registerContract({ ...base, mode: 'por_professor', value: '' }).body.terms.fixed_cents, 0, 'por professor dispensa o valor')
  const bad = registerContract({ ...base, teachers: '0', billing_day: '29', months: '61', starts_on: '' }).errors
  assert.deepEqual(Object.keys(bad).sort(), ['billing_day', 'months', 'starts_on', 'teachers'])
  assert.match(registerSummary('Escola A', body), /8 vagas de professor.*1\.600 por mês.*R\$\u00a01\.500,00 por mês.*dia 10/)
})
