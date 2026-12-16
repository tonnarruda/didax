import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  emptyRegisterForm,
  registerContract,
  registerSummary,
  adjustmentForm,
  balanceOf,
  billingSchools,
  chargeHistory,
  dayAfter,
  editPlanLines,
  fixedMonthly,
  endPlan,
  monthsBetween,
  nextPeriod,
  payableCharges,
  paymentForm,
  renewForm,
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
  { id: 'c:2026-02', period: '2026-02', status: 'vencida', partial: true, balance_cents: 140_000, school_id: 'a', school_name: 'Escola A' },
  { id: 'c:2026-03', period: '2026-03', status: 'a_vencer', balance_cents: 240_000, school_id: 'b', school_name: 'Escola B' },
  { id: 'c:2026-01', period: '2026-01', status: 'paga', balance_cents: 0, school_id: 'a', school_name: 'Escola A' },
  { id: 'c:2026-04', period: '2026-04', status: 'cancelada', balance_cents: 0, school_id: 'c', school_name: 'Colégio C' },
]

test('mensalidades: filtro por situação, parcial, mês e escola', () => {
  assert.equal(filterCharges(charges, { status: 'vencida' }).length, 1)
  assert.equal(filterCharges(charges, { status: 'parcial' })[0].id, 'c:2026-02')
  assert.equal(filterCharges(charges, { period: '2026-03' })[0].id, 'c:2026-03')
  assert.equal(filterCharges(charges, { school: 'a' }).length, 2)
  assert.equal(filterCharges(charges, { status: 'paga', school: 'b' }).length, 0)
})

test('Financeiro: escolas do filtro, sem repetir, por nome', () => {
  assert.deepEqual(billingSchools(charges), [
    { id: 'c', name: 'Colégio C' },
    { id: 'a', name: 'Escola A' },
    { id: 'b', name: 'Escola B' },
  ])
})

test('mensalidades que recebem pagamento: com saldo, não canceladas, da mais antiga', () => {
  assert.deepEqual(
    payableCharges(charges).map((c) => c.id),
    ['c:2026-02', 'c:2026-03'],
  )
  assert.equal(balanceOf(charges, ['c:2026-02', 'c:2026-03', 'c:2026-01']), 380_000)
})

test('pagamento: data, valor até o saldo escolhido, ao menos uma mensalidade', () => {
  const ok = paymentForm({ paid_on: '2026-03-04', value: '3.800,00', note: ' pix ', charge_ids: ['c:2026-02', 'c:2026-03'] }, charges, '2026-03-05')
  assert.deepEqual(ok.body, { paid_on: '2026-03-04', amount_cents: 380_000, note: 'pix', charge_ids: ['c:2026-02', 'c:2026-03'] })
  const over = paymentForm({ paid_on: '2026-03-04', value: '3.800,01', charge_ids: ['c:2026-02', 'c:2026-03'] }, charges, '2026-03-05')
  assert.match(over.errors.value, /no máximo R\$\s?3\.800,00/)
  const bad = paymentForm({ paid_on: '2026-03-06', value: '0', charge_ids: [] }, charges, '2026-03-05')
  assert.match(bad.errors.paid_on, /depois de hoje/)
  assert.match(bad.errors.value, /valor/)
  assert.match(bad.errors.charge_ids, /ao menos uma/)
  assert.match(paymentForm({ paid_on: '', value: '1', charge_ids: ['c:2026-02'] }, charges).errors.paid_on, /data/)
  assert.match(paymentForm({ paid_on: '2026-03-04', value: '1', note: 'x'.repeat(201), charge_ids: ['c:2026-02'] }, charges, '2026-03-05').errors.note, /longa/)
})

test('ajuste: valor até o saldo e motivo obrigatório', () => {
  const feb = charges[0]
  assert.deepEqual(adjustmentForm({ value: '1.400,00', reason: ' 1º mês grátis ' }, feb).body, { amount_cents: 140_000, reason: '1º mês grátis' })
  assert.match(adjustmentForm({ value: '1.400,01', reason: 'x' }, feb).errors.value, /no máximo/)
  assert.match(adjustmentForm({ value: '10', reason: ' ' }, feb).errors.reason, /motivo/)
})

test('histórico da mensalidade: pagamentos com a parte dela e ajustes', () => {
  const entries = [
    { id: 'pay_2', kind: 'pagamento', amount_cents: 480_000, allocations: [{ charge_id: 'c:2026-02', cents: 240_000 }, { charge_id: 'c:2026-03', cents: 240_000 }] },
    { id: 'adj_1', kind: 'ajuste', amount_cents: 10_000, charge_id: 'c:2026-02' },
    { id: 'adj_2', kind: 'ajuste', amount_cents: 10_000, charge_id: 'c:2026-03' },
  ]
  const h = chargeHistory(entries, 'c:2026-02')
  assert.deepEqual(
    h.map((e) => [e.id, e.cents, Boolean(e.split)]),
    [
      ['pay_2', 240_000, true],
      ['adj_1', 10_000, false],
    ],
  )
})

test('meses do "vale a partir de" e mês seguinte', () => {
  assert.deepEqual(monthsBetween('2026-11', '2027-02'), ['2026-11', '2026-12', '2027-01', '2027-02'])
  assert.deepEqual(monthsBetween('2027-03', '2027-02'), [])
  assert.equal(nextPeriod('2026-12'), '2027-01')
  assert.equal(nextPeriod('2026-05'), '2026-06')
})

test('prévia da edição em frases', () => {
  const lines = editPlanLines({ update: ['2026-07', '2026-08'], kept: ['2026-06'], added: [], cancel: ['2027-01'], blocked: [] }, '2026-06')
  assert.deepEqual(lines, [
    '2 mensalidades passam a ter o valor novo a partir de jun/2026.',
    'jun/2026 fica com o valor anterior porque já tem pagamento ou ajuste.',
    'jan/2027 é cancelada.',
  ])
  assert.match(editPlanLines({ blocked: ['2026-12'] }, '2026-06')[0], /Estorne antes/)
  assert.deepEqual(editPlanLines(null), [])
})

test('encerramento: data na vigência, motivo, o que cancela e o que barra', () => {
  const c = { id: 'ctr', starts_on: '2026-02-15', ends_on: '2027-02-14' }
  const list = [
    { contract_id: 'ctr', period: '2026-09', status: 'a_vencer' },
    { contract_id: 'ctr', period: '2026-10', status: 'a_vencer' },
    { contract_id: 'ctr', period: '2026-11', status: 'paga', moved: true },
    { contract_id: 'ctr', period: '2026-12', status: 'cancelada' },
    { contract_id: 'old', period: '2026-12', status: 'a_vencer' },
  ]
  const p = endPlan({ ended_on: '2026-09-10', reason: 'fechou' }, c, list)
  assert.equal(p.errors, null)
  assert.deepEqual(p.cancel, ['2026-10'])
  assert.deepEqual(p.blocked, ['2026-11'])
  const bad = endPlan({ ended_on: '2027-03-01', reason: '' }, c, list)
  assert.match(bad.errors.ended_on, /vigência/)
  assert.match(bad.errors.reason, /motivo/)
  // Data futura: editar o fim, não encerrar (achado do QA, TC-09).
  assert.match(endPlan({ ended_on: '2026-09-11', reason: 'x' }, c, list, '2026-09-10').errors.ended_on, /edite o fim/)
})

test('renovação: só o que mudou, meses e valor do valor fechado', () => {
  const cur = { version: 3, mode: 'por_professor', teachers: 10, credits_per_teacher: 200, billing_day: 10, monthly_cents: 240_000 }
  assert.deepEqual(renewForm(cur, { teachers: '12', credits_per_teacher: '200', billing_day: '10', months: '12' }).body, { version: 3, months: 12, teachers: 12 })
  assert.match(renewForm(cur, { teachers: '0', credits_per_teacher: '200', billing_day: '10', months: '61' }).errors.months, /60/)
  const fixed = { ...cur, mode: 'valor_fechado', monthly_cents: 150_000 }
  assert.deepEqual(renewForm(fixed, { teachers: '10', credits_per_teacher: '200', billing_day: '10', months: '24', value: '1.600,00' }).body, {
    version: 3,
    months: 24,
    monthly_cents: 160_000,
  })
  assert.match(renewForm(fixed, { teachers: '10', credits_per_teacher: '200', billing_day: '10', months: '12', value: '' }).errors.value, /valor/)
  assert.equal(dayAfter('2027-02-14'), '2027-02-15')
  assert.equal(dayAfter('2026-12-31'), '2027-01-01')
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
      title: 'Escola A: mensalidade vencida',
      detail: 'R$ 10,00 vencido em aberto.',
      to: '/escolas/sch_a/contrato',
      action: 'Ver mensalidades',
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

test('Financeiro: vencidas primeiro, depois a vencer, depois pagas e isentas (mais recente primeiro)', () => {
  const list = [
    { id: 'i1', status: 'isenta', due_on: '2026-04-10' },
    { id: 'p1', status: 'paga', due_on: '2026-01-10' },
    { id: 'a1', status: 'a_vencer', due_on: '2026-03-10' },
    { id: 'v2', status: 'vencida', due_on: '2026-02-10', school_name: 'B' },
    { id: 'p2', status: 'paga', due_on: '2026-02-10' },
    { id: 'v1', status: 'vencida', due_on: '2026-01-10' },
    { id: 'v3', status: 'vencida', due_on: '2026-02-10', school_name: 'A' },
  ]
  assert.deepEqual(
    sortCharges(list).map((c) => c.id),
    ['v1', 'v3', 'v2', 'a1', 'p2', 'p1', 'i1'],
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

test('edição: valor combinado por mês também se edita; por professor, não', () => {
  const fixed = { version: 2, mode: 'valor_fechado', annual_cents: 0, monthly_cents: 240_000, teachers: 10, credits_per_teacher: 200, billing_day: 10, starts_on: '2026-08-15', ends_on: '2027-08-14', notes: '' }
  const form = { teachers: '10', credits_per_teacher: '200', billing_day: '10', ends_on: '2027-08-14', notes: '', value: '2.600,00' }
  assert.equal(fixedMonthly(fixed), true)
  assert.deepEqual(contractEdit(fixed, form).body, { version: 2, monthly_cents: 260_000 })
  assert.match(contractEdit(fixed, { ...form, value: '' }).errors.value, /valor/)
  assert.equal(fixedMonthly({ ...fixed, annual_cents: 1 }), false)
  assert.equal(fixedMonthly({ ...fixed, mode: 'por_professor' }), false)
})
