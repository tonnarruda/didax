import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  compositionLabel, decimalLabel, pointsLabel, questionCountLabel, questionTypeLabel, shortChoices, studentOrder, totalPoints,
} from './questionLabels.js'

test('pointsLabel: vírgula decimal e singular só no 1', () => {
  assert.equal(pointsLabel(1), '1 ponto')
  assert.equal(pointsLabel(1.5), '1,5 pontos')
  assert.equal(pointsLabel(2), '2 pontos')
  assert.equal(pointsLabel(0.25), '0,25 pontos')
  assert.equal(pointsLabel(10), '10 pontos')
})

test('decimalLabel: arredonda a 2 casas e tolera lixo', () => {
  assert.equal(decimalLabel(9.5), '9,5')
  assert.equal(decimalLabel(1 / 3), '0,33')
  assert.equal(decimalLabel('abc'), '0')
})

test('questionCountLabel e questionTypeLabel', () => {
  assert.equal(questionCountLabel(1), '1 questão')
  assert.equal(questionCountLabel(0), '0 questões')
  assert.equal(questionTypeLabel('mcq'), 'Múltipla escolha')
  assert.equal(questionTypeLabel('true_false'), 'Verdadeiro ou falso')
  assert.equal(questionTypeLabel('open'), 'Discursiva')
})

test('compositionLabel: ordem fixa e só os tipos presentes', () => {
  const items = [{ type: 'open' }, { type: 'mcq' }, { type: 'mcq' }, { type: 'true_false' }, { type: 'open' }]
  assert.equal(compositionLabel(items), '2 múltipla escolha · 1 V ou F · 2 discursivas')
  assert.equal(compositionLabel([{ type: 'open' }]), '1 discursiva')
  assert.equal(compositionLabel([]), '')
})

test('totalPoints ignora valor inválido', () => {
  assert.equal(totalPoints([{ points: 1 }, { points: '1.5' }, { points: 'x' }, {}]), 2.5)
})

test('studentOrder: aplica a permutação e mantém o índice original', () => {
  const items = ['a', 'b', 'c'].map((p) => ({ prompt: p }))
  const out = studentOrder(items, [2, 0, 1])
  assert.deepEqual(out.map((o) => o.item.prompt), ['c', 'a', 'b'])
  assert.deepEqual(out.map((o) => o.index), [2, 0, 1])
  assert.deepEqual(out.map((o) => o.number), [1, 2, 3])
})

test('studentOrder: sem ordem, ou ordem inválida, devolve a ordem da prova', () => {
  const items = ['a', 'b', 'c'].map((p) => ({ prompt: p }))
  const plain = [0, 1, 2]
  assert.deepEqual(studentOrder(items).map((o) => o.index), plain)
  assert.deepEqual(studentOrder(items, [0, 0, 1]).map((o) => o.index), plain, 'repetida')
  assert.deepEqual(studentOrder(items, [0, 1]).map((o) => o.index), plain, 'tamanho errado')
  assert.deepEqual(studentOrder(items, [0, 1, 7]).map((o) => o.index), plain, 'fora da faixa')
  assert.deepEqual(studentOrder(items, [0, 1, 1.5]).map((o) => o.index), plain, 'não inteiro')
})

test('shortChoices: duas colunas só com todas curtas', () => {
  assert.equal(shortChoices(['7/8', '4/12']), true)
  assert.equal(shortChoices(['curta', 'x'.repeat(33)]), false)
  assert.equal(shortChoices(['só uma']), false)
})
