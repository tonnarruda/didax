import { test } from 'node:test'
import assert from 'node:assert/strict'
import { canManageCredits, canSeeCredits, creditModeLabel } from './credits.js'

test('professor não vê crédito', () => {
  assert.equal(canSeeCredits('professor', false), false)
  assert.equal(canManageCredits('professor', false), false)
})

test('coordenação gere e direção só consulta', () => {
  assert.equal(canSeeCredits('coordenador', false), true)
  assert.equal(canManageCredits('coordenador', false), true)
  assert.equal(canSeeCredits('diretor', false), true)
  assert.equal(canManageCredits('diretor', false), false)
})

test('modo ativo e sombra', () => {
  assert.equal(creditModeLabel('active'), 'ativo')
  assert.equal(creditModeLabel('shadow'), 'sombra')
})
