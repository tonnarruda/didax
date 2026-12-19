import { test } from 'node:test'
import assert from 'node:assert/strict'
import { answerLabel, trueFalseLabel } from './answerLabel.js'

test('verdadeiro ou falso em português', () => {
  assert.equal(trueFalseLabel('true'), 'Verdadeiro')
  assert.equal(trueFalseLabel(' FALSE '), 'Falso')
  assert.equal(trueFalseLabel('v'), 'Verdadeiro')
  assert.equal(trueFalseLabel('f'), 'Falso')
  assert.equal(trueFalseLabel('24'), '24')
})

test('só traduz questão de verdadeiro ou falso', () => {
  assert.equal(answerLabel('true', 'true_false'), 'Verdadeiro')
  assert.equal(answerLabel('true', 'open'), 'true')
})
