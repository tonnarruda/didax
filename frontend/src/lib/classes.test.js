import { test } from 'node:test'
import assert from 'node:assert/strict'

import { initialSelection, rowErrors, subjectErrorsFromDetails, subjectsPayload, subjectsSummary } from './classes.js'

const matrix = [
  {
    id: 'mat',
    code: 'MAT',
    name: 'Matemática',
    isMandatory: true,
    weeklyLessonsDefault: 5,
  },
  {
    id: 'por',
    code: 'POR',
    name: 'Língua Portuguesa',
    isMandatory: true,
    weeklyLessonsDefault: 5,
  },
  {
    id: 'er',
    code: 'ER',
    name: 'Ensino Religioso',
    isMandatory: false,
    weeklyLessonsDefault: 1,
  },
]

test('criação: obrigatórias marcadas, aulas do padrão da matriz', () => {
  const rows = initialSelection(matrix)
  assert.deepEqual(
    rows.map((r) => [r.subjectId, r.selected, r.weeklyLessons, r.teacherUserId]),
    [
      ['mat', true, '5', ''],
      ['por', true, '5', ''],
      ['er', false, '1', ''],
    ],
  )
})

test('edição: marcadas as da turma, com professor e aulas atuais', () => {
  const rows = initialSelection(matrix, [{ subjectId: 'er', weeklyLessons: 2, teacher: { id: 't1', name: 'Eva' } }])
  assert.deepEqual(
    rows.map((r) => [r.subjectId, r.selected, r.weeklyLessons, r.teacherUserId]),
    [
      ['mat', false, '5', ''],
      ['por', false, '5', ''],
      ['er', true, '2', 't1'],
    ],
  )
})

test('corpo: só marcadas; aulas só quando diferem do padrão', () => {
  const rows = initialSelection(matrix)
  rows[0].teacherUserId = 't1'
  rows[1].weeklyLessons = '4'
  assert.deepEqual(subjectsPayload(rows), [
    { subjectId: 'mat', teacherUserId: 't1' },
    { subjectId: 'por', weeklyLessons: 4 },
  ])
  rows[1].selected = false
  assert.deepEqual(subjectsPayload(rows), [{ subjectId: 'mat', teacherUserId: 't1' }])
})

test('aulas de 0 a 20, só nas marcadas', () => {
  const rows = initialSelection(matrix)
  rows[0].weeklyLessons = '21'
  rows[1].weeklyLessons = ''
  rows[2].weeklyLessons = '-1' // desmarcada: não conta
  assert.deepEqual(Object.keys(rowErrors(rows)), ['mat', 'por'])
  rows[0].weeklyLessons = '0'
  rows[1].weeklyLessons = '2.5'
  assert.deepEqual(Object.keys(rowErrors(rows)), ['por'])
  rows[0].weeklyLessons = '20' // o limite é aceito (SPEC-003: 0 a 20)
  rows[1].weeklyLessons = '21'
  assert.deepEqual(Object.keys(rowErrors(rows)), ['por'])
})

test('erros do 422 caem na disciplina pelo índice do corpo enviado', () => {
  const payload = [{ subjectId: 'por' }, { subjectId: 'er' }]
  const errs = subjectErrorsFromDetails(
    [
      { field: 'subjects[1].subjectId', reason: 'NOT_IN_MATRIX' },
      { field: 'subjects[0].teacherUserId', reason: 'NOT_TEACHER' },
      { field: 'subjects[0].weeklyLessons', reason: 'out_of_range' },
      { field: 'name', reason: 'required' },
      { field: 'subjects[9].subjectId', reason: 'x' },
    ],
    payload,
    (r) => r,
  )
  assert.deepEqual(errs, { er: 'NOT_IN_MATRIX', por: 'NOT_TEACHER' })
})

test('resumo das disciplinas', () => {
  assert.equal(subjectsSummary([]), 'Sem disciplinas')
  assert.equal(
    subjectsSummary([
      { name: 'Matemática', teacher: { name: 'Eva' } },
      { name: 'Artes', teacher: null },
    ]),
    'Matemática (Eva), Artes (sem professor)',
  )
})
