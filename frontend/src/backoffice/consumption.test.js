import assert from 'node:assert/strict'
import { test } from 'node:test'

import { consumptionCsv, costPerCredit, filterConsumption, formatUSDPerCredit, runwayDays, vsReference } from './format.js'

test('runwayDays: dias no ritmo dos últimos 7 dias', () => {
  // US$ 10 disponíveis, US$ 7 em 7 dias = US$ 1/dia → 10 dias.
  assert.equal(runwayDays(10e6, 7e6), 10)
  assert.equal(runwayDays(10.5e6, 7e6), 10) // arredonda para baixo: não promete o dia que não cobre
  assert.equal(runwayDays(10e6, 0), null) // sem gasto, sem previsão
  assert.equal(runwayDays(0, 7e6), 0)
  assert.equal(runwayDays(-1, 7e6), 0)
})

test('costPerCredit: custo ÷ créditos, null sem crédito', () => {
  assert.equal(costPerCredit(630_000, 72), 8750)
  assert.equal(costPerCredit(100_000, 0), null)
})

test('filterConsumption: nome sem acento e caixa, e modo', () => {
  const rows = [
    { school_name: 'Escola São José', mode: 'ativo' },
    { school_name: 'Colégio Horizonte', mode: 'sombra' },
  ]
  assert.deepEqual(filterConsumption(rows, { text: 'sao jo' }).map((r) => r.school_name), ['Escola São José'])
  assert.deepEqual(filterConsumption(rows, { mode: 'sombra' }).map((r) => r.school_name), ['Colégio Horizonte'])
  assert.equal(filterConsumption(rows, { text: 'COLEGIO', mode: 'ativo' }).length, 0)
  assert.equal(filterConsumption(rows).length, 2)
})

test('consumptionCsv: BOM, ";" e dólar com vírgula', () => {
  const csv = consumptionCsv('2026-11', [
    {
      school_name: 'Escola; A', mode: 'ativo', allowance: 100, used: 72, percent: 72, credits: 72, from_packages: 0, overage: 0,
      calls: 11, cost_micro_usd: 630_000, micro_usd_per_credit: 8750, flag: 'folga', top_feature: 'plano_gerar',
    },
    { school_name: 'B', mode: 'sombra', allowance: 0, used: 0, percent: 0, credits: 0, from_packages: 0, overage: 0, calls: 1, cost_micro_usd: 100_000, flag: 'sem_cobranca' },
  ])
  const lines = csv.split('\r\n')
  assert.ok(csv.startsWith('﻿mes;escola;'))
  assert.ok(lines[1].startsWith('2026-11;"Escola; A";Ativo;100;72;72;72;0;0;11;'), lines[1])
  assert.match(lines[1], /;0,6300;0,0088;Peso alto: folga;/)
  // Sem franquia e sem crédito: % e US$/crédito vazios, não zero.
  assert.equal(lines[2], '2026-11;B;Sombra;0;0;;0;0;0;1;0,1000;;Custo sem crédito;')
})

test('formatUSDPerCredit e vsReference: 0,02004 não vira "0,02" sem sinal', () => {
  assert.equal(formatUSDPerCredit(20_041), 'US$ 0,0200')
  assert.equal(vsReference(20_041, 20_000), '+0,2%')
  assert.equal(vsReference(8_750, 20_000), '−56%')
  assert.equal(vsReference(50_000, 20_000), '+150%')
  assert.equal(vsReference(20_000, 20_000), '0%')
  assert.equal(vsReference(20_001, 20_000), '0%')
})
