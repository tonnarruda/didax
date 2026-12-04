import assert from 'node:assert/strict'
import { test } from 'node:test'

import { aiQualityRows, rateOf } from './format.js'

test('rateOf mostra a taxa e a base; sem base, traço', () => {
  assert.equal(rateOf(0.6, 3, 5), '60% · 3 de 5')
  assert.equal(rateOf(null, 0, 0), '—')
  assert.equal(rateOf(0, 0, 4), '0% · 0 de 4')
})

test('aiQualityRows descreve cada funcionalidade', () => {
  const [prova, material] = aiQualityRows({ rows: [
    { feature: 'prova', generated: 5, published: 3, pending: 1, discarded: 1, approval: 0.6, tracked: 2, edited: 1, edit_rate: 0.5,
      changed_share: 0.125, untracked: 1, used: 2, use_rate: 0.4, use_base: 5, calls: 10, errors: 1, failure_rate: 0.1, avg_cost_micro_usd: 20000 },
    { feature: 'material', generated: 2, published: 1, pending: 1, discarded: 0, approval: 0.5, tracked: 1, edited: 1, edit_rate: 1,
      changed_share: 0.5, untracked: 0, used: 0, use_rate: null, use_base: 0, calls: 0, errors: 0, failure_rate: null, avg_cost_micro_usd: null },
  ] })
  assert.deepEqual(
    [prova.label, prova.approval, prova.states, prova.edit, prova.changed, prova.untracked, prova.use, prova.failure, prova.cost],
    ['Gerar prova', '60% · 3 de 5', '1 em rascunho · 1 na lixeira', '50% · 1 de 2', '13% do conteúdo mudado',
      '1 sem registro (gerado antes da medição)', '40% · 2 de 5', '10% · 1 de 10', 'US$ 0,02'],
  )
  assert.deepEqual([material.use, material.failure, material.cost, material.untracked], ['não se aplica', '—', '—', ''])
  // Sem nada gerado, sem a linha de estados.
  assert.equal(aiQualityRows({ rows: [{ feature: 'material', generated: 0, pending: 0, discarded: 0 }] })[0].states, '')
})
