import { test } from 'node:test'
import assert from 'node:assert/strict'

import { aiBudgetView, dayMonth } from './aiBudget.js'

test('sem franquia, o cartão não aparece', () => {
  assert.equal(aiBudgetView(null), null)
  assert.equal(aiBudgetView({ configured: false, percent: 0 }), null)
})

test('ritmo baixo: dura o mês', () => {
  const v = aiBudgetView({ configured: true, percent: 32, level: 'ok', resets_on: '2027-01-01' })
  assert.equal(v.used, '32% usado')
  assert.equal(v.forecast, 'No ritmo atual, dura até o fim do mês')
  assert.equal(v.resets, 'Renova em 01/01')
  assert.equal(v.tone, 'ok')
  assert.equal(v.alert, '')
})

test('acabando: projeção e alerta', () => {
  const v = aiBudgetView({ configured: true, percent: 84, level: 'warn', resets_on: '2027-01-01', projected_end_on: '2026-12-26' })
  assert.equal(v.forecast, 'No ritmo atual, acaba em 26/12')
  assert.equal(v.tone, 'warn')
  assert.match(v.alert, /acabando/)
})

test('esgotado: barra cheia, nunca passa de 100%', () => {
  const v = aiBudgetView({ configured: true, percent: 104, level: 'exhausted', resets_on: '2027-01-01' })
  assert.equal(v.bar, 100)
  assert.equal(v.used, '100% usado')
  assert.equal(v.forecast, 'Pausada até 01/01')
  assert.match(v.alert, /Letramento segue/)
})

test('data inválida não quebra', () => {
  assert.equal(dayMonth('x'), '')
})

test('limite de IA atingido: franquia e semanal, não outros erros', async () => {
  const { aiLimitReached } = await import('./aiBudget.js')
  assert.equal(aiLimitReached({ code: 'ai_budget_exhausted' }), true)
  assert.equal(aiLimitReached({ code: 'ai_weekly_limit' }), true)
  assert.equal(aiLimitReached({ code: 'rate_limited' }), false)
  assert.equal(aiLimitReached(null), false)
})
