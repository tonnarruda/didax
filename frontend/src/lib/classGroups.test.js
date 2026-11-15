import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { groupStudentClasses, ownAttendance } from './classGroups.js'

describe('groupStudentClasses', () => {
  it('mostra a turma uma vez, com as disciplinas dentro', () => {
    const g = groupStudentClasses([
      { id: '1', name: '6º ano A', grade: '6º ano', subject: 'Geografia' },
      { id: '2', name: '6º ano A', grade: '6º ano', subject: 'Ciências' },
      { id: '3', name: '6º ano A', grade: '6º ano', subject: 'Matemática' },
      { id: '4', name: 'Reforço', grade: '6º ano', subject: 'Matemática' },
    ])
    assert.equal(g.length, 2)
    assert.equal(g[0].name, '6º ano A')
    assert.deepEqual(g[0].subjects.map((s) => s.subject), ['Ciências', 'Geografia', 'Matemática'])
    assert.equal(g[1].name, 'Reforço')
  })
})

describe('ownAttendance', () => {
  it('conta só as marcações do aluno', () => {
    const r = ownAttendance([
      { marks: [{ student_id: 'a', present: true }] },
      { marks: [{ student_id: 'a', present: false }] },
      { marks: [{ student_id: 'b', present: true }] },
      { marks: [{ student_id: 'a', present: true }] },
    ], 'a')
    assert.deepEqual(r, { present: 2, total: 3, percent: 66.7 })
    assert.equal(ownAttendance([], 'a').percent, null)
  })
})
