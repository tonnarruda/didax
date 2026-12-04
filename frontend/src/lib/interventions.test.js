import assert from 'node:assert/strict'
import { test } from 'node:test'

import { activeForSkill, activityProgress, baselineRows, interventionDates, interventionMeta, interventionStatus } from './interventions.js'

const it1 = {
  id: 'itv_1', class_id: 'cls_7a', class_name: '7º A', subject: 'Ciências', skill_codes: ['EF07CI02'], status: 'active',
  responsible_name: 'Prof. Ana', created_at: '2026-12-04T12:00:00Z',
  students: [{ id: 's2', name: 'Camila Duarte' }, { id: 's1', name: 'Bruno Carvalho' }],
  activities: [{ id: 'asm_1' }],
  baseline: { students: [
    { student_id: 's1', skill_code: 'EF07CI02', status: 'hypothesis', percent: 50 },
    { student_id: 's2', skill_code: 'EF07CI02', status: 'difficulty', percent: 12.5 },
  ] },
}

test('interventionMeta resume turma, habilidades, alunos e responsável', () => {
  assert.equal(interventionMeta(it1), '7º A • Ciências • EF07CI02 • 2 alunos • 1 atividade • Resp.: Prof. Ana')
})

test('baselineRows ordena por nome e descreve a situação', () => {
  assert.deepEqual(baselineRows(it1), [
    { id: 's1', name: 'Bruno Carvalho', skills: ['Hipótese em EF07CI02, 50%'] },
    { id: 's2', name: 'Camila Duarte', skills: ['Dificuldade em EF07CI02, 12,5%'] },
  ])
})

test('activityProgress conta envios e avisa rascunho e removida', () => {
  assert.equal(activityProgress({ status: 'published', submitted: 2, recipients: 3 }), '2 de 3 enviaram')
  assert.equal(activityProgress({ status: 'published', submitted: 1, recipients: 3 }), '1 de 3 enviou')
  assert.equal(activityProgress({ status: 'draft', submitted: 0, recipients: 3 }), 'Ainda não publicada: nenhum aluno recebeu')
  assert.equal(activityProgress({ missing: true }), 'Atividade removida')
})

test('activeForSkill só pega em andamento, da turma e da habilidade', () => {
  const list = [it1, { ...it1, id: 'itv_2', status: 'done' }, { ...it1, id: 'itv_3', class_id: 'cls_7b' }, { ...it1, id: 'itv_4', skill_codes: ['EF07CI07'] }]
  assert.deepEqual(activeForSkill(list, 'cls_7a', 'EF07CI02').map((i) => i.id), ['itv_1'])
})

test('rótulos de situação e datas', () => {
  assert.equal(interventionStatus('done').label, 'Concluída')
  assert.equal(interventionStatus('x').label, 'x')
  assert.equal(interventionDates(it1), 'Aberta em 04/12/2026')
  assert.equal(interventionDates({ ...it1, status: 'done', closed_at: '2026-12-10T12:00:00Z' }), 'Aberta em 04/12/2026 · concluída em 10/12/2026')
})
