import assert from 'node:assert/strict'
import { test } from 'node:test'

import { creditsStatus, featureName, monthName, usagePercent, usageTone } from './aiCredits.js'

test('créditos da escola: barra e faixas', () => {
  assert.equal(usagePercent(80, 100), 80)
  assert.equal(usagePercent(108, 100), 100)
  assert.equal(usagePercent(1, 0), null)
  assert.equal(usageTone(79), 'ok')
  assert.equal(usageTone(80), 'warn')
  assert.equal(usageTone(100), 'out')
})

test('créditos da escola: situação do saldo', () => {
  assert.match(creditsStatus({ blocked: true, used: 300, allowance: 300, mode: 'ativo' }), /bloqueada/)
  assert.match(creditsStatus({ blocked: false, used: 300, allowance: 300, mode: 'ativo', grants: [{ remaining: 1200 }] }), /créditos extras \(1\.200/)
  // Sombra nunca diz que a IA parou.
  const shadow = creditsStatus({ blocked: false, used: 300, allowance: 300, mode: 'sombra', grants: [] })
  assert.match(shadow, /continua liberada/)
  assert.doesNotMatch(shadow, /bloquead/)
  assert.match(creditsStatus({ used: 85, allowance: 100, mode: 'ativo', grants: [] }), /85%/)
  assert.match(creditsStatus({ used: 10, allowance: 100, mode: 'ativo', grants: [] }), /renova no dia 1/)
  assert.equal(creditsStatus(null), '')
})

test('créditos da escola: nomes', () => {
  assert.equal(featureName('plano_gerar'), 'Planos de aula')
  assert.equal(featureName('xyz'), 'xyz')
  assert.equal(monthName('2026-11'), 'novembro de 2026')
})
