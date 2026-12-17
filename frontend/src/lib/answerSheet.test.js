import { test } from 'node:test'
import assert from 'node:assert/strict'

import { sheetSummary, sheetSupport } from './answerSheet.js'

test('objetivas com bolha e discursivas com quadro', () => {
  const s = sheetSupport([{ type: 'mcq', choices: ['a', 'b'] }, { type: 'open', points: 2 }, { type: 'true_false' }])
  assert.equal(s.ok, true)
  assert.deepEqual(s.objective, [1, 3])
  assert.deepEqual(s.open, [2])
  assert.equal(sheetSummary(s), '2 questões objetivas com bolhas, corrigidas pelo gabarito · a discursiva 2 com quadro para o aluno escrever, lido pela IA')
})

test('prova só discursiva também tem caderno', () => {
  const s = sheetSupport([{ type: 'open', points: 3 }])
  assert.equal(s.ok, true)
  assert.equal(sheetSummary(s), 'a discursiva 1 com quadro para o aluno escrever, lido pela IA')
})

test('limites da folha', () => {
  assert.equal(sheetSupport([{ type: 'mcq', choices: ['a', 'b', 'c', 'd', 'e', 'f'] }]).ok, false)
  assert.equal(sheetSupport(Array.from({ length: 91 }, () => ({ type: 'true_false' }))).ok, false)
  assert.equal(sheetSupport([]).ok, false)
})
