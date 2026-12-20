import { test } from 'node:test'
import assert from 'node:assert/strict'

import { liveCodeLabel, quizReady, quizStatusLabel, scoreRows } from './quiz.js'

test('quiz só fica pronto com pergunta e alternativas', () => {
  assert.equal(quizReady({ questions: [] }), false)
  assert.equal(quizReady({ questions: [{ prompt: 'Quanto é 1/2?', choices: ['2', '4'] }] }), true)
  assert.equal(quizStatusLabel({ questions: [] }), 'Rascunho')
  assert.equal(quizStatusLabel({ questions: [{ prompt: 'Q', choices: ['a', 'b'] }] }), 'Pronto')
})

test('código da sala e placar do relatório', () => {
  assert.equal(liveCodeLabel('ab12cd'), 'AB12CD')
  assert.deepEqual(scoreRows({ scores: [{ name: 'Aluno Demo', score: 1 }] }), [{ name: 'Aluno Demo', score: 1 }])
})
