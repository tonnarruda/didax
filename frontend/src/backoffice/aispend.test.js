import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  axisDays,
  dailyAverage,
  dailySeries,
  dailyTicks,
  failureRows,
  formatTokens,
  perUseLabel,
  personLabel,
  sharePct,
  spendBRL,
  spendCsv,
  spendCsvName,
  spendHeadline,
  tickLabel,
} from './aispend.js'

const line = (o = {}) => ({
  calls: 0,
  errors: 0,
  input_tokens: 0,
  output_tokens: 0,
  cache_read_tokens: 0,
  cache_write_tokens: 0,
  cost_micro_usd: 0,
  cost_cents: 0,
  error_cost_micro_usd: 0,
  error_cost_cents: 0,
  unpriced: 0,
  refunds: 0,
  refunded_credits: 0,
  ...o,
})

test('spendBRL não esconde gasto abaixo de 1 centavo', () => {
  assert.equal(spendBRL(0, 0), 'R$ 0,00')
  assert.equal(spendBRL(0, 1_000), '< R$ 0,01')
  assert.equal(spendBRL(2_250, 3_750_000), 'R$ 22,50')
})

test('sharePct, perUseLabel e formatTokens', () => {
  assert.equal(sharePct(25, 100), 25)
  assert.equal(sharePct(1, 0), null)
  assert.equal(perUseLabel(2_250, 5), 'R$ 4,50')
  assert.equal(perUseLabel(3, 10), 'R$ 0,003')
  assert.equal(perUseLabel(0, 0), '—')
  assert.equal(formatTokens(850), '850')
  assert.equal(formatTokens(12_400), '12,4 mil')
  assert.equal(formatTokens(3_250_000), '3,3 mi')
})

test('personLabel: chamada sem pessoa é do sistema', () => {
  assert.equal(personLabel({ user_id: '', name: '' }), 'Sem pessoa (tarefa do sistema)')
  assert.equal(personLabel({ user_id: 'usr_a', name: 'Ana' }), 'Ana')
  assert.equal(personLabel({ user_id: 'usr_a', name: '' }), 'usr_a')
})

test('failureRows: só com falha ou devolução, maior custo de falha primeiro', () => {
  const rows = failureRows([
    line({ feature: 'a', errors: 0, refunds: 0 }),
    line({ feature: 'b', errors: 1, error_cost_micro_usd: 100 }),
    line({ feature: 'c', errors: 2, error_cost_micro_usd: 900 }),
    line({ feature: 'd', refunds: 3 }),
  ])
  assert.deepEqual(
    rows.map((r) => r.feature),
    ['c', 'b', 'd'],
  )
})

test('spendHeadline: projeção só no mês corrente; contrato só com receita', () => {
  const d = {
    current: true,
    days_elapsed: 10,
    days_in_month: 31,
    projection_cents: 6_975,
    brl_per_usd_cents: 600,
    revenue_cents: 192_000,
    total: line({ calls: 5, errors: 1, cost_cents: 2_250, cost_micro_usd: 3_750_000, error_cost_cents: 300, refunds: 1, refunded_credits: 3 }),
  }
  const h = spendHeadline(d)
  assert.equal(h.cost, 'R$ 22,50')
  assert.match(h.costSub, /US\$ 3,75 no câmbio de R\$ 6,00 · 5 chamadas/)
  assert.equal(h.projection, 'R$ 69,75')
  assert.equal(h.projectionSub, 'ritmo de 10 de 31 dias')
  assert.equal(h.perUse, 'R$ 4,50')
  assert.equal(h.failures, 'R$ 3,00')
  assert.equal(h.failuresSub, '1 falha · 1 uso devolvido (3 créditos)')
  assert.equal(h.contractShare, 1)
  const closed = spendHeadline({ ...d, current: false, revenue_cents: 0 })
  assert.equal(closed.projection, null)
  assert.equal(closed.contractShare, null)
})

test('spendCsv: BOM, ";", vírgula decimal e o recorte certo', () => {
  const base = {
    period: '2026-03',
    school_id: '',
    school_name: '',
    total: line({ calls: 2, cost_cents: 600, cost_micro_usd: 1_000_000 }),
    features: [{ feature: 'plano_gerar', ...line({ calls: 2, cost_cents: 600, cost_micro_usd: 1_000_000 }) }],
    models: [{ model: 'claude-opus-5-5', ...line({ calls: 2 }) }],
    schools: [{ school_name: 'Escola; A', ...line({ calls: 2 }) }],
    people: [{ user_id: '', name: '', ...line({ calls: 1 }) }],
  }
  const csv = spendCsv(base)
  const lines = csv.split('\r\n')
  assert.ok(csv.startsWith('\ufeffrecorte;nome;'))
  assert.equal(lines[1], 'total;todas as escolas;2;0;0;0;0;0;6,00;1,0000;0,00;0;0')
  assert.match(lines[2], /^funcionalidade;Gerar plano de aula;/)
  assert.match(lines[3], /^modelo;claude-opus-5-5;/)
  assert.match(lines[4], /^escola;"Escola; A";/)
  assert.equal(spendCsvName(base), 'gastos-ia-2026-03.csv')
  const one = spendCsv({ ...base, school_id: 'sch_a', school_name: 'Escola A' })
  assert.match(one, /pessoa;Sem pessoa \(tarefa do sistema\);1;/)
  assert.doesNotMatch(one, /^escola;/m)
  assert.equal(spendCsvName({ ...base, school_id: 'sch_a' }), 'gastos-ia-2026-03-sch_a.csv')
})

test('dailySeries: um ponto por dia, futuro marcado no mês corrente', () => {
  const d = { period: '2026-02', days_in_month: 28, days_elapsed: 10, current: true, days: [{ day: '2026-02-03', calls: 4, cost_cents: 250 }] }
  const s = dailySeries(d)
  assert.equal(s.length, 28)
  assert.deepEqual(s[2], { day: '2026-02-03', n: 3, cents: 250, calls: 4, future: false })
  assert.equal(s[0].cents, 0)
  assert.equal(s[9].future, false)
  assert.equal(s[10].future, true)
  assert.equal(
    dailySeries({ ...d, current: false }).some((x) => x.future),
    false,
  )
})

test('dailyTicks, tickLabel, dailyAverage e axisDays', () => {
  assert.deepEqual(dailyTicks(1_860), [0, 500, 1_000, 1_500, 2_000])
  assert.deepEqual(dailyTicks(0), [0, 100])
  assert.deepEqual(dailyTicks(90), [0, 25, 50, 75, 100])
  assert.equal(tickLabel(500), 'R$ 5')
  assert.equal(tickLabel(250), 'R$ 2,50')
  assert.equal(dailyAverage({ current: true, days_elapsed: 10, days_in_month: 31, total: { cost_cents: 2_250 } }), 225)
  assert.equal(dailyAverage({ current: false, days_elapsed: 31, days_in_month: 31, total: { cost_cents: 3_100 } }), 100)
  assert.deepEqual(axisDays(31), [1, 5, 10, 15, 20, 25, 31])
  assert.deepEqual(axisDays(30, 10), [1, 10, 20, 30])
})
