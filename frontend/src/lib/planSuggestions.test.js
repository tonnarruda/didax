import { test } from 'node:test'
import assert from 'node:assert/strict'

import { planSuggestions } from './planSuggestions.js'

const stage = { name: 'Abertura', duration_minutes: 10 }

test('plano sem etapas não recebe sugestão', () => {
  assert.deepEqual(planSuggestions({ stages: [] }), [])
  assert.deepEqual(planSuggestions(null), [])
})

test('propõe o que falta, no máximo duas', () => {
  const got = planSuggestions({ stages: [stage], activities: [], homework: '', assessment: [] })
  assert.deepEqual(got.map((s) => s.action), ['generate_exercises', 'generate_homework'])
})

test('pula o que o plano já tem e o que foi dispensado', () => {
  const c = { stages: [stage], activities: [{ title: 'x' }], homework: 'Lista 3', assessment: ['Participação'] }
  assert.deepEqual(planSuggestions(c, [], []).map((s) => s.action), ['generate_rubric', 'generate_slides'])
  assert.deepEqual(planSuggestions(c, ['generate_rubric'], []).map((s) => s.action), ['generate_slides'])
})

test('avaliação com dois critérios não pede rubrica', () => {
  const c = { stages: [stage], activities: [{}], homework: 'x', assessment: ['a', 'b'] }
  assert.deepEqual(planSuggestions(c, [], []).map((s) => s.action), ['generate_slides'])
})

const complete = { stages: [stage], activities: [{}], homework: 'x', assessment: ['a', 'b'] }

test('plano que já tem slides associados não sugere gerar slides', () => {
  const materials = [{ id: 'mat_1', type: 'worksheet' }, { id: 'mat_2', type: 'slides' }]
  assert.deepEqual(planSuggestions(complete, [], materials), [])
})

test('material associado que não é slide não conta como slides', () => {
  const materials = [{ id: 'mat_1', type: 'worksheet' }, { id: 'mat_3', type: 'other' }]
  assert.deepEqual(planSuggestions(complete, [], materials).map((s) => s.action), ['generate_slides'])
})

test('enquanto os materiais carregam, não sugere slides', () => {
  assert.deepEqual(planSuggestions(complete), [])
  assert.deepEqual(planSuggestions(complete, [], null), [])
})
