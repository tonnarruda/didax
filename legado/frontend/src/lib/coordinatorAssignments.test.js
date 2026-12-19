import assert from 'node:assert/strict'
import { test } from 'node:test'

import { blocksRemoval, groupByGrade, groupState, reachLabel, splitByClass, toggleGroup, withClass } from './coordinatorAssignments.js'

const classes = [
  { id: 'b', name: '6º B', grade: '6º ano' },
  { id: 'x', name: 'Reforço', grade: '' },
  { id: 'c', name: '7º A', grade: '7º ano' },
  { id: 'a', name: '6º A', grade: '6º ano' },
]

test('agrupa por série, em ordem, com "sem série" no fim', () => {
  const groups = groupByGrade(classes)
  assert.deepEqual(groups.map((g) => g.label), ['6º ano', '7º ano', 'Sem série'])
  assert.deepEqual(groups[0].classes.map((c) => c.name), ['6º A', '6º B'])
})

test('marca e desmarca a série inteira', () => {
  const [sexto] = groupByGrade(classes)
  let sel = toggleGroup(new Set(['c']), sexto, true)
  assert.deepEqual([...sel].sort(), ['a', 'b', 'c'])
  assert.equal(groupState(sel, sexto), 'all')
  sel = toggleGroup(sel, sexto, false)
  assert.deepEqual([...sel], ['c'])
  assert.equal(groupState(new Set(['a']), sexto), 'some')
  assert.equal(groupState(new Set(), sexto), 'none')
})

test('separa quem já coordena a turma de quem pode ser adicionado', () => {
  const coords = [
    { id: 'u1', name: 'Célia', class_ids: ['a', 'b'] },
    { id: 'u2', name: 'Rui', class_ids: [] },
  ]
  const { assigned, available } = splitByClass(coords, 'a')
  assert.deepEqual(assigned.map((c) => c.id), ['u1'])
  assert.deepEqual(available.map((c) => c.id), ['u2'])
})

test('põe e tira a turma sem mexer nas outras nem duplicar', () => {
  const celia = { id: 'u1', class_ids: ['a', 'b'] }
  assert.deepEqual(withClass(celia, 'c', true), ['a', 'b', 'c'])
  assert.deepEqual(withClass(celia, 'a', true), ['b', 'a'])
  assert.deepEqual(withClass(celia, 'a', false), ['b'])
})

test('só recusa tirar a última turma de quem vê só as turmas dele', () => {
  assert.equal(blocksRemoval({ reach: 'classes', class_ids: ['a'] }, 'a'), true)
  assert.equal(blocksRemoval({ reach: 'classes', class_ids: ['a', 'b'] }, 'a'), false)
  // Quem vê a escola inteira pode ficar sem turma: não perde nada.
  assert.equal(blocksRemoval({ reach: 'school', class_ids: ['a'] }, 'a'), false)
})

test('descreve o que o coordenador vê, a partir da turma', () => {
  assert.equal(reachLabel({ reach: 'school', class_ids: ['a', 'b'] }), 'Vê a escola inteira')
  assert.equal(reachLabel({ reach: 'classes', class_ids: ['a'] }), 'Vê só esta turma')
  assert.equal(reachLabel({ reach: 'classes', class_ids: ['a', 'b'] }), 'Vê esta e mais 1 turma')
  assert.equal(reachLabel({ reach: 'classes', class_ids: ['a', 'b', 'c'] }), 'Vê esta e mais 2 turmas')
})
