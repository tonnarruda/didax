import { test } from 'node:test'
import assert from 'node:assert/strict'

import { bnccSearch, toggleCode, typedCode } from './bnccPicker.js'

test('bnccSearch: ao abrir, carrega o recorte na hora, sem digitar', () => {
  const s = bnccSearch({ subject: 'Matemática', grade: '6º ano' })
  assert.equal(s.q, '')
  assert.equal(s.delay, 0)
  assert.deepEqual(s.options, { stage: 'EF', subject: 'Matemática', grade: '6º ano', limit: 40 })
})

test('bnccSearch: digitando, espera 250 ms; uma letra só não busca', () => {
  assert.equal(bnccSearch({ query: 'f', subject: 'Matemática', grade: '6º ano' }), null)
  const s = bnccSearch({ query: ' frações ', subject: 'Matemática', grade: '6º ano' })
  assert.equal(s.q, 'frações')
  assert.equal(s.delay, 250)
})

test('bnccSearch: sem disciplina ou série não busca', () => {
  assert.equal(bnccSearch({ subject: '', grade: '6º ano' }), null)
  assert.equal(bnccSearch({ subject: 'Matemática', grade: ' ' }), null)
})

test('bnccSearch: Infantil traz a etapa inteira', () => {
  const s = bnccSearch({ subject: 'Linguagem', grade: 'Infantil 5' })
  assert.equal(s.options.stage, 'EI')
  assert.equal(s.options.limit, 100)
})

test('toggleCode: liga, desliga e não repete', () => {
  assert.deepEqual(toggleCode(['A'], 'B'), ['A', 'B'])
  assert.deepEqual(toggleCode(['A', 'B'], 'A'), ['B'])
  assert.deepEqual(toggleCode(['A'], ''), ['A'])
})

test('typedCode: reconhece código BNCC digitado, em qualquer caixa', () => {
  assert.equal(typedCode('ef05ma03'), 'EF05MA03')
  assert.equal(typedCode(' EI03EF01 '), 'EI03EF01')
  assert.equal(typedCode('EM13MAT101'), 'EM13MAT101')
  assert.equal(typedCode('frações'), '')
  assert.equal(typedCode('EF05'), '')
})
