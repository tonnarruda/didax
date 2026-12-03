import assert from 'node:assert/strict'
import { test } from 'node:test'

import { calibrationSummary, formatMargin, marginOf, projectedCredits, validWeight, versionChanges, weightsDiff } from './format.js'

const REF = 20_000
// prova: peso 3, 15 créditos, US$ 0,45 (US$ 0,03/crédito); chat: custo sem crédito; anual: sem uso.
const features = [
  { feature: 'prova', weight: 3, credits: 15, calls: 5, cost_micro_usd: 450_000, flag: 'prejuizo' },
  { feature: 'chat', weight: 5, credits: 0, calls: 2, cost_micro_usd: 50_000, flag: 'sem_cobranca' },
  { feature: 'plano_anual', weight: 5, credits: 0, calls: 0, cost_micro_usd: 0, flag: '' },
]

test('validWeight: inteiro de 1 ao teto', () => {
  assert.ok(validWeight(1) && validWeight('7') && validWeight(100))
  for (const bad of [0, 101, 2.5, '', 'a', null, -1]) assert.equal(validWeight(bad), false, String(bad))
})

test('projectedCredits: escala pelo peso; sem crédito, uma ação por chamada', () => {
  assert.equal(projectedCredits(features[0], 5), 25)
  assert.equal(projectedCredits(features[1], 2), 4)
  assert.equal(projectedCredits(features[2], 9), 0)
})

test('marginOf e formatMargin', () => {
  assert.equal(marginOf(450_000, 15, REF), -0.5)
  assert.equal(marginOf(1, 0, REF), null)
  assert.equal(formatMargin(-0.5), '−50%')
  assert.equal(formatMargin(0.3), '+30%')
  assert.equal(formatMargin(0.004), '0%')
  assert.equal(formatMargin(null), '—')
})

test('calibrationSummary: margem atual e projetada com os pesos editados', () => {
  const now = calibrationSummary(features, {}, REF)
  // Hoje só a prova cobrou: 15 créditos contra US$ 0,50 de custo total.
  assert.equal(now.credits, 15)
  assert.equal(now.cost, 500_000)
  assert.equal(now.calls, 7)
  assert.equal(now.alerts, 2)
  assert.equal(now.perCredit, 33_333)
  // Projeção conta o chat como se cobrasse 5 por chamada: (0,45 + 0,05) ÷ (15 + 10).
  assert.equal(Math.round(now.projectedMargin * 100), 0)
  // Prova a 5 e chat a 2: 0,50 ÷ (25 + 4) = US$ 0,0172 por crédito: +14%.
  const edited = calibrationSummary(features, { prova: 5, chat: 2 }, REF)
  assert.equal(Math.round(edited.projectedMargin * 100), 14)
  assert.equal(edited.margin, now.margin) // a margem real não muda com a edição
})

test('weightsDiff e versionChanges: só o que mudou', () => {
  const current = { prova: 3, chat: 5, plano_anual: 5 }
  assert.deepEqual(weightsDiff(current, { prova: 5, chat: 5 }), [{ feature: 'prova', from: 3, to: 5 }])
  assert.deepEqual(weightsDiff(current, {}), [])
  const history = [
    { version: 'v3', weights: { prova: 5, chat: 4 } },
    { version: 'v2', weights: { prova: 5, chat: 5 } },
    { version: 'v1', weights: { prova: 3, chat: 5 } },
  ]
  assert.deepEqual(versionChanges(history, 0), [{ feature: 'chat', from: 5, to: 4 }])
  assert.deepEqual(versionChanges(history, 1), [{ feature: 'prova', from: 3, to: 5 }])
  assert.deepEqual(versionChanges(history, 2), []) // a mais antiga não tem anterior
})
