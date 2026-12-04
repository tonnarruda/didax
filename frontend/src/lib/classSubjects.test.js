import assert from 'node:assert/strict'
import { test } from 'node:test'

import { bySubject, pickSubject, subjectLabel, subjectOptions, uniqueById } from './classSubjects.js'
import { examScope, teacherOptions } from './teacherOptions.js'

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

// Bug da F2-06: a turma vinha com subject "Ciências, Matemática" e a
// professora de Ciências via essa string como disciplina única.
const turma7A = {
  id: 'cls_7a', name: '7º A', grade: '7º ano', subject: 'Ciências, Matemática',
  subjects: ['Ciências', 'Matemática'], my_subjects: ['Ciências'],
}

test('bySubject usa só as disciplinas do usuário na turma', () => {
  const rows = bySubject([turma7A])
  assert.equal(rows.length, 1)
  assert.equal(rows[0].subject, 'Ciências')
  assert.equal(rows[0].subject_label, 'Ciências, Matemática')
  assert.deepEqual(teacherOptions(rows, 'subject', ['Ciências', 'Matemática']).options, ['Ciências'])
})

test('bySubject abre uma linha por disciplina para quem vê todas', () => {
  const rows = bySubject([{ ...turma7A, my_subjects: ['Ciências', 'Matemática'] }])
  assert.deepEqual(rows.map((r) => r.subject), ['Ciências', 'Matemática'])
  const scope = examScope(rows, { subject: 'Matemática', grade: '7º ano' }, { subjects: ['Ciências', 'Matemática'], grades: ['7º ano'] })
  assert.deepEqual(scope.classes.map((c) => c.id), ['cls_7a'])
  assert.equal(uniqueById(rows).length, 1)
})

test('bySubject mantém turma antiga sem disciplinas', () => {
  const old = { id: 'cls_old', subject: 'Geografia', subjects: [] }
  assert.deepEqual(bySubject([old]), [old])
  assert.deepEqual(bySubject(null), [])
})
