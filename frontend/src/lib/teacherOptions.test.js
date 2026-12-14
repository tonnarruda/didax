import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { examScope, teacherOptions } from './teacherOptions.js'

const GRADES = ['1º ano', '5º ano', '6º ano', '7º ano', '9º ano', '1º ano EM']
const SUBJECTS = ['Matemática', 'Português', 'História', 'Ciências']

describe('teacherOptions', () => {
  it('séries: só as das turmas do professor, sem repetir e na ordem da lista', () => {
    const r = teacherOptions(
      [{ grade: '7º ano' }, { grade: '6º ano' }, { grade: '7º ano' }, { grade: ' 6º ano ' }],
      'grade',
      GRADES,
    )
    assert.deepEqual(r, { options: ['6º ano', '7º ano'], restricted: true })
  })

  it('disciplinas: só as das turmas do professor, na ordem da lista', () => {
    const classes = [
      { grade: '6º ano', subject: 'Português' },
      { grade: '7º ano', subject: 'Matemática' },
      { grade: '7º ano', subject: 'Português' },
    ]
    assert.deepEqual(teacherOptions(classes, 'subject', SUBJECTS).options, ['Matemática', 'Português'])
  })

  it('mantém valor fora da lista padrão, no fim', () => {
    const r = teacherOptions([{ grade: 'Multisseriada' }, { grade: '5º ano' }], 'grade', GRADES)
    assert.deepEqual(r.options, ['5º ano', 'Multisseriada'])
  })

  it('sem turma com o campo preenchido, devolve a lista completa', () => {
    assert.deepEqual(teacherOptions([], 'grade', GRADES), { options: GRADES, restricted: false })
    assert.deepEqual(teacherOptions([{ subject: '' }, {}], 'subject', SUBJECTS), { options: SUBJECTS, restricted: false })
    assert.deepEqual(teacherOptions(null, 'grade', GRADES), { options: GRADES, restricted: false })
  })

  it('não inclui valor que nenhuma turma tem (falsificação)', () => {
    const r = teacherOptions([{ grade: '6º ano', subject: 'Ciências' }], 'subject', SUBJECTS)
    assert.deepEqual(r.options, ['Ciências'])
    assert.ok(!r.options.includes('Matemática'))
  })
})

describe('examScope', () => {
  const ALL = { subjects: SUBJECTS, grades: GRADES }
  const classes = [
    { id: 'm7', name: 'Mat 7º A', subject: 'Matemática', grade: '7º ano' },
    { id: 'm9', name: 'Mat 9º B', subject: 'Matemática', grade: '9º ano' },
    { id: 'c7', name: 'Ciê 7º C', subject: 'Ciências', grade: '7º ano' },
  ]

  it('disciplinas do professor; séries e turmas da disciplina escolhida', () => {
    const r = examScope(classes, { subject: 'Matemática', grade: '9º ano' }, ALL)
    assert.deepEqual(r.subjects, ['Matemática', 'Ciências'])
    assert.deepEqual(r.grades, ['7º ano', '9º ano'])
    assert.deepEqual(r.classes.map((c) => c.id), ['m9'])
    assert.equal(r.restricted, true)
  })

  it('não oferece série que o professor não dá naquela disciplina (falsificação)', () => {
    const r = examScope(classes, { subject: 'Ciências', grade: '7º ano' }, ALL)
    assert.deepEqual(r.grades, ['7º ano'])
    assert.ok(!r.grades.includes('9º ano'))
    assert.deepEqual(r.classes.map((c) => c.id), ['c7'])
  })

  it('sem turmas, devolve as listas completas e nenhuma turma', () => {
    const r = examScope([], { subject: '', grade: '1º ano' }, ALL)
    assert.deepEqual(r, { subjects: SUBJECTS, grades: GRADES, classes: [], restricted: false })
  })

  it('plano de aula: Português no 1º ano e Matemática no 2º ano não cruzam as séries', () => {
    const own = [
      { id: 'p1', name: 'Port 1º A', subject: 'Língua Portuguesa', grade: '1º ano' },
      { id: 'm2', name: 'Mat 2º A', subject: 'Matemática', grade: '2º ano' },
    ]
    const all = { subjects: ['Língua Portuguesa', 'Matemática'], grades: ['1º ano', '2º ano', '3º ano'] }
    assert.deepEqual(examScope(own, { subject: 'Língua Portuguesa' }, all).grades, ['1º ano'])
    assert.deepEqual(examScope(own, { subject: 'Matemática' }, all).grades, ['2º ano'])
  })
})
