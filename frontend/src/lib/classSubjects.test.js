import assert from 'node:assert/strict'
import { test } from 'node:test'

import { pickSubject, subjectLabel, subjectOptions } from './classSubjects.js'

const klass = { teachers: [
  { teacher_id: 'ana', subject: 'Ciências' },
  { teacher_id: 'beto', subject: 'Matemática' },
  { teacher_id: 'beto', subject: 'Física' },
] }

test('professor vê as suas disciplinas; coordenação e direção, todas', () => {
  assert.deepEqual(subjectOptions(klass, { id: 'beto', role: 'professor' }), ['Matemática', 'Física'])
  assert.deepEqual(subjectOptions(klass, { id: 'ana', role: 'professor' }), ['Ciências'])
  assert.deepEqual(subjectOptions(klass, { id: 'celia', role: 'coordenador' }), ['Ciências', 'Matemática', 'Física'])
  assert.deepEqual(subjectOptions(klass, { id: 'dir', role: 'administrador' }), ['Ciências', 'Matemática', 'Física'])
  assert.deepEqual(subjectOptions(null, { id: 'x' }), [])
})

test('pickSubject mantém a escolha válida e cai na primeira', () => {
  assert.equal(pickSubject(['A', 'B'], 'B'), 'B')
  assert.equal(pickSubject(['A', 'B'], 'C'), 'A')
  assert.equal(pickSubject([], 'C'), '')
  assert.equal(subjectLabel(''), 'Sem disciplina')
})
