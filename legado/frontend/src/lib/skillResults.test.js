import assert from 'node:assert/strict'
import { test } from 'node:test'

import { percentLabel, skillResultsNotes } from './skillResults.js'

test('porcentagem em pt-BR', () => {
  assert.equal(percentLabel(62.5), '62,5%')
  assert.equal(percentLabel(75), '75%')
  assert.equal(percentLabel(null), '0%')
  assert.equal(percentLabel('x'), '—')
})

test('notas do que entra e do que fica de fora', () => {
  assert.deepEqual(skillResultsNotes({ counted: 1, pending: 0, without_detail: 0, items_without_skill: [] }), [
    'Baseado em 1 correção concluída.',
  ])
  assert.deepEqual(skillResultsNotes({ counted: 12, pending: 3, without_detail: 2, items_without_skill: [2, 5] }), [
    'Baseado em 12 correções concluídas.',
    '3 correções pendentes ainda não entram.',
    '2 correções sem nota por questão (feitas antes da atualização ou só pela nota total) não entram.',
    'As questões 2, 5 não têm habilidade BNCC e não aparecem aqui.',
  ])
  assert.deepEqual(skillResultsNotes(null), [])
})
