import assert from 'node:assert/strict'
import { test } from 'node:test'

import { MAX_PLANS, planIdsPayload, plansCoverageWarning, planUpdatedLabel, togglePlan } from './examPlans.js'

const plan = (i) => ({ id: `pln_${i}`, info: { title: `Plano ${i}` }, updated_at: '2026-12-03T15:00:00Z' })

test('marca, desmarca e respeita o limite de planos', () => {
  let sel = togglePlan([], plan(1))
  assert.deepEqual(sel, [{ id: 'pln_1', title: 'Plano 1', updated_at: '2026-12-03T15:00:00Z' }])
  sel = togglePlan(sel, plan(1))
  assert.deepEqual(sel, [])
  for (let i = 0; i < MAX_PLANS + 3; i++) sel = togglePlan(sel, plan(i))
  assert.equal(sel.length, MAX_PLANS)
  // Desmarcar continua valendo no limite.
  assert.equal(togglePlan(sel, plan(0)).length, MAX_PLANS - 1)
})

test('plano sem título', () => {
  assert.equal(togglePlan([], { id: 'x', info: { title: '' } })[0].title, 'Plano sem título')
})

test('aviso quando há mais planos que questões', () => {
  assert.equal(plansCoverageWarning(0, 5), '')
  assert.equal(plansCoverageWarning(3, 3), '')
  assert.match(plansCoverageWarning(4, 3), /4 planos e a prova tem 3 questões.*pelo menos 4 questões/)
  assert.match(plansCoverageWarning(2, 1), /1 questão:/)
})

test('plan_ids só vai no pedido quando há plano', () => {
  assert.deepEqual(planIdsPayload([]), {})
  assert.deepEqual(planIdsPayload([{ id: 'a' }, { id: 'a' }, { id: 'b' }]), { plan_ids: ['a', 'b'] })
})

test('data de atualização em Brasília', () => {
  assert.equal(planUpdatedLabel('2026-12-04T01:00:00Z'), 'atualizado em 03/12')
  assert.equal(planUpdatedLabel(''), '')
})
