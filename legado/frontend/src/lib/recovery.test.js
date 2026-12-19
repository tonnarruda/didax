import assert from 'node:assert/strict'
import { test } from 'node:test'

import { RECOVERY_LEVELS, candidateLabel, levelOf, recoveryCandidates, recoveryOrigin } from './recovery.js'

const group = {
  skill_code: 'EF07CI02',
  students: [
    { student_id: 's1', student_name: 'Bruno Carvalho', class_id: 'cls_7a', status: 'difficulty', percent: 0 },
    { student_id: 's9', student_name: 'Outro', class_id: 'cls_7b', status: 'difficulty', percent: 10 },
    { student_id: 's2', student_name: 'Camila Duarte', class_id: 'cls_7a', status: 'hypothesis', percent: 50 },
  ],
}

test('recoveryCandidates fica só com a turma escolhida', () => {
  assert.deepEqual(recoveryCandidates(group, 'cls_7a').map((s) => s.student_id), ['s1', 's2'])
  assert.deepEqual(recoveryCandidates(group, 'cls_8a'), [])
  assert.deepEqual(recoveryCandidates(null, 'cls_7a'), [])
})

test('candidateLabel mostra situação e acerto', () => {
  assert.equal(candidateLabel(group.students[2]), 'Camila Duarte · Hipótese, 50%')
  assert.equal(candidateLabel({ status: 'difficulty', percent: 12.5 }), 'Aluno sem nome · Dificuldade, 12,5%')
})

test('levelOf começa mais fácil por padrão', () => {
  assert.deepEqual(levelOf('').difficulties, ['easy', 'medium'])
  assert.deepEqual(levelOf('easy').difficulties, ['easy'])
  assert.equal(RECOVERY_LEVELS.length, 3)
})

test('recoveryOrigin resume a foto do diagnóstico', () => {
  const names = { s1: 'Bruno Carvalho' }
  const o = recoveryOrigin({
    skill_codes: ['EF07CI02'], diagnosed_at: '2026-12-04T15:00:00Z',
    students: [
      { student_id: 's1', skill_code: 'EF07CI02', status: 'difficulty', percent: 0 },
      { student_id: 'sx', skill_code: 'EF07CI02', status: 'hypothesis', percent: 55.6 },
    ],
  }, (id) => names[id])
  assert.equal(o.skills, 'EF07CI02')
  assert.equal(o.when, '04/12/2026')
  assert.deepEqual(o.students.map((s) => s.text), [
    'Bruno Carvalho · dificuldade em EF07CI02, 0%',
    'Aluno removido · hipótese em EF07CI02, 55,6%',
  ])
  assert.equal(recoveryOrigin(null), null)
})
