import { test } from 'node:test'
import assert from 'node:assert/strict'

import { aiBudgetView, aiLimitReached, dayMonth, daysUntil } from './aiBudget.js'

// 21/12/2026 às 15h em Brasília.
const NOW = new Date('2026-12-21T18:00:00Z')

test('sem franquia, o cartão não aparece', () => {
  assert.equal(aiBudgetView(null, NOW), null)
  assert.equal(aiBudgetView({ configured: false, percent: 0 }, NOW), null)
})

test('com folga: verde, mostra o que resta e quando renova, sem previsão', () => {
  const v = aiBudgetView({ configured: true, percent: 30, level: 'ok', resets_on: '2027-01-01' }, NOW)
  assert.equal(v.value, '70%')
  assert.equal(v.label, '70% disponível')
  assert.equal(v.tone, 'ok')
  assert.equal(v.renews, 'Renova em 01/01')
  assert.equal(v.countdown, 'faltam 11 dias')
  assert.equal(v.forecast, '')
  assert.equal(v.alert, '')
})

test('da metade para baixo: âmbar; ritmo que esgota antes mostra quando acaba', () => {
  const v = aiBudgetView({ configured: true, percent: 75, level: 'ok', resets_on: '2027-01-01', projected_end_on: '2026-12-28' }, NOW)
  assert.equal(v.value, '25%')
  assert.equal(v.tone, 'warn')
  assert.equal(v.forecast, 'No ritmo atual, acaba em 28/12.')
  assert.equal(v.alert, '')
})

test('acabando: âmbar com aviso', () => {
  const v = aiBudgetView({ configured: true, percent: 90, level: 'warn', resets_on: '2027-01-01', projected_end_on: '2026-12-24' }, NOW)
  assert.equal(v.tone, 'warn')
  assert.match(v.alert, /acabando/)
})

test('esgotada: vermelho, 0%, nunca negativo, e o Letramento segue', () => {
  const v = aiBudgetView({ configured: true, percent: 104, level: 'exhausted', resets_on: '2027-01-01' }, NOW)
  assert.equal(v.left, 0)
  assert.equal(v.value, '0%')
  assert.equal(v.tone, 'danger')
  assert.equal(v.forecast, 'A IA está pausada até renovar.')
  assert.match(v.alert, /Letramento segue/)
})

test('dias até renovar no fuso de Brasília', () => {
  assert.equal(daysUntil('2027-01-01', NOW), 11)
  // 31/12 às 23h em Brasília (já 01/01 em UTC): falta 1 dia.
  assert.equal(daysUntil('2027-01-01', new Date('2027-01-01T02:00:00Z')), 1)
  assert.equal(aiBudgetView({ configured: true, percent: 0, level: 'ok', resets_on: '2027-01-01' }, new Date('2026-12-31T15:00:00Z')).countdown, 'amanhã')
  assert.equal(daysUntil('x', NOW), null)
})

test('data inválida não quebra', () => {
  assert.equal(dayMonth('x'), '')
})

test('limite de IA atingido: franquia e semanal, não outros erros', () => {
  assert.equal(aiLimitReached({ code: 'ai_budget_exhausted' }), true)
  assert.equal(aiLimitReached({ code: 'ai_weekly_limit' }), true)
  assert.equal(aiLimitReached({ code: 'rate_limited' }), false)
  assert.equal(aiLimitReached(null), false)
})
