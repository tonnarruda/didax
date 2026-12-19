import assert from 'node:assert/strict'
import { test } from 'node:test'

import { pruneTargets, studentsOf, targetLabel, toggleTarget } from './targeting.js'

const classes = [
  { id: 'b', name: '7º B', students: [{ id: 's9', name: 'Zeca' }] },
  { id: 'a', name: '7º A', students: [{ id: 's2', name: 'Rui' }, { id: 's1', name: 'Lia' }] },
]

test('alunos das turmas escolhidas, por turma e nome', () => {
  assert.deepEqual(studentsOf(classes).map((s) => `${s.className} ${s.name}`), ['7º A Lia', '7º A Rui', '7º B Zeca'])
  assert.deepEqual(studentsOf([]), [])
})

test('desmarcar a turma tira os alunos dela da lista', () => {
  assert.deepEqual(pruneTargets(['s1', 's9'], [classes[1]]), ['s1'])
  assert.deepEqual(pruneTargets([], classes), [])
})

test('rótulo e marcação', () => {
  assert.equal(targetLabel([]), 'Turma inteira')
  assert.equal(targetLabel(undefined), 'Turma inteira')
  assert.equal(targetLabel(['s1']), '1 aluno')
  assert.equal(targetLabel(['s1', 's2']), '2 alunos')
  assert.deepEqual(toggleTarget(['s1'], 's2'), ['s1', 's2'])
  assert.deepEqual(toggleTarget(['s1', 's2'], 's1'), ['s2'])
})

test('studentsOf esconde o aluno anonimizado', () => {
  const classes = [{ id: 'c1', name: '7º A', students: [{ id: 's1', name: 'Lia' }, { id: 's2', name: 'Aluno removido 75E7', anonymized: true }] }]
  assert.deepEqual(studentsOf(classes).map((s) => s.id), ['s1'])
  // Direcionada a ele antes de anonimizar: sai quando a turma muda.
  assert.deepEqual(pruneTargets(['s1', 's2'], classes), ['s1'])
})
