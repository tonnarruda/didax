import { test } from 'node:test'
import assert from 'node:assert/strict'

import { correctionOverview, turmaProgress } from './correctionHome.js'

const classes = [
  { id: 'c1', name: '9º A', students: [{ id: 's1' }, { id: 's2' }, { id: 's3' }] },
  { id: 'c2', name: '9º B', students: [{ id: 's4' }] },
]

test('conta entregues e corrigidas por turma e põe primeiro o que falta corrigir', () => {
  const assessments = [
    { id: 'a1', title: 'Antiga', class_ids: ['c1'], updated_at: '2026-12-01' },
    { id: 'a2', title: 'Nova', class_ids: ['c1', 'c2'], updated_at: '2026-12-10' },
    { id: 'a3', title: 'Pendente', class_ids: ['c1'], updated_at: '2026-11-01' },
  ]
  const subs = [
    { assessment_id: 'a3', class_id: 'c1', status: 'pending' },
    { assessment_id: 'a2', class_id: 'c1', status: 'graded' },
  ]
  const rows = correctionOverview(assessments, classes, subs)
  assert.deepEqual(rows.map((r) => r.title), ['Pendente', 'Nova', 'Antiga'])
  const nova = rows[1]
  assert.deepEqual(nova.turmas.map((t) => [t.className, t.students, t.received, t.graded]), [['9º A', 3, 1, 1], ['9º B', 1, 0, 0]])
})

test('atividade direcionada conta só os alunos escolhidos', () => {
  const [row] = correctionOverview([{ id: 'a', class_ids: ['c1'], student_ids: ['s2'] }], classes, [])
  assert.equal(row.turmas[0].students, 1)
})

test('turmaProgress', () => {
  assert.equal(turmaProgress({ students: 35, received: 12, graded: 8 }), '12 de 35 entregues · 8 corrigidas')
  assert.equal(turmaProgress({ students: 1, received: 0, graded: 0 }), '0 de 1 entregue')
  assert.equal(turmaProgress({ students: 0, received: 0 }), 'Nenhum aluno na turma')
})
