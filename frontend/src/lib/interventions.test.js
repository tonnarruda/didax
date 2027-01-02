import assert from 'node:assert/strict'
import { test } from 'node:test'

import { activeForSkill, activityProgress, baselineRows, interventionDates, interventionStatus, mergeInterventions } from './interventions.js'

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

import { activityEvidenceNote, comparisonRows, missingText, outcomeInfo, skillSummaryText } from './interventions.js'

const cmp = {
  ...it1,
  frozen: true,
  comparison: {
    changes: [
      { student_id: 's1', skill_code: 'EF07CI02', outcome: 'isolated_gain', delta: 50, missing_questions: 0, missing_assessments: 1,
        before: { status: 'hypothesis', percent: 50 }, after: { percent: 100, questions: 5, assessments: 1 } },
      { student_id: 's2', skill_code: 'EF07CI02', outcome: 'no_evidence', missing_questions: 3, missing_assessments: 2,
        before: { status: 'difficulty', percent: 12.5 } },
    ],
    skills: [{ skill_code: 'EF07CI02', students: 2, counts: { isolated_gain: 1, no_evidence: 1 }, compared: 1, before_avg: 50, after_avg: 100 }],
  },
}

test('comparisonRows descreve antes, depois e o que falta', () => {
  // O que pede atenção primeiro: sem resultado antes de melhora isolada.
  assert.deepEqual(comparisonRows(cmp).map((r) => [r.name, r.before, r.after, r.afterEvidence, r.delta, r.outcome, r.missing]), [
    ['Camila Duarte', 'Dificuldade, 12,5%', '—', '', '', 'no_evidence', 'Faltam 3 questões e 2 avaliações para contar'],
    ['Bruno Carvalho', 'Hipótese, 50%', '100%', '5 questões em 1 avaliação', '+50 p.p.', 'isolated_gain', 'Falta 1 avaliação para contar'],
  ])
})

test('melhora isolada é dita como "ainda não conta"', () => {
  assert.equal(outcomeInfo('isolated_gain').label, 'Melhora isolada (ainda não conta)')
  assert.equal(outcomeInfo('reached').label, 'Atingiu o critério')
  assert.equal(missingText({ missing_questions: 0, missing_assessments: 0 }), '')
})

test('resumos da habilidade e da lista', () => {
  assert.equal(skillSummaryText(cmp.comparison.skills[0]), '0 de 2 atingiram o critério · média do aluno com resultado depois: 50% → 100%')
  assert.equal(skillSummaryText({ students: 3, counts: {}, compared: 0 }), '0 de 3 atingiram o critério · ninguém tem resultado depois ainda')
})

test('atividade corrigida antes da abertura fica fora do depois', () => {
  assert.equal(activityEvidenceNote({ status: 'published', evidence_after: 0, evidence_before: 6 }), 'Corrigida antes da intervenção: fica fora do depois')
  assert.equal(activityEvidenceNote({ status: 'published', evidence_after: 2, evidence_before: 0 }), '2 alunos com nota depois da abertura')
  assert.equal(activityEvidenceNote({ status: 'draft', evidence_after: 0, evidence_before: 0 }), '')
})

import { measuresAfter, nextStep, resultCount, tagTone } from './interventions.js'

test('nextStep segue o ciclo: atividade, aguardando, resultado, encerrada', () => {
  const base = { status: 'active', activities: [], comparison: { changes: [] } }
  assert.equal(nextStep(base), 'activity')
  const withAct = { ...base, activities: [{ id: 'a' }], comparison: { changes: [{ student_id: 's1', outcome: 'no_evidence' }] } }
  assert.equal(nextStep(withAct), 'waiting')
  const withResult = { ...withAct, comparison: { changes: [{ student_id: 's1', outcome: 'improving' }, { student_id: 's1', outcome: 'reached' }, { student_id: 's2', outcome: 'no_evidence' }] } }
  assert.equal(nextStep(withResult), 'result')
  assert.equal(resultCount(withResult), 1)
  assert.equal(nextStep({ ...withResult, status: 'done' }), 'closed')
  assert.equal(nextStep(null), 'closed')
})

test('atividade corrigida só antes da abertura não deixa a intervenção "aguardando"', () => {
  const base = { status: 'active', comparison: { changes: [] } }
  assert.equal(nextStep({ ...base, activities: [{ id: 'a', evidence_before: 50, evidence_after: 0 }] }), 'activity')
  assert.equal(nextStep({ ...base, activities: [{ id: 'a', missing: true }] }), 'activity')
  assert.equal(nextStep({ ...base, activities: [{ id: 'a', evidence_before: 50 }, { id: 'b' }] }), 'waiting')
  assert.equal(measuresAfter({ evidence_before: 3, evidence_after: 1 }), true)
  assert.equal(measuresAfter({ status: 'draft' }), true)
})

test('atividade só em rascunho pede publicar, não aguardar correção (A-37)', () => {
  const base = { status: 'active', comparison: { changes: [] } }
  assert.equal(nextStep({ ...base, activities: [{ id: 'a', status: 'draft' }] }), 'publish')
  assert.equal(nextStep({ ...base, activities: [{ id: 'a', status: 'draft' }, { id: 'b', status: 'published' }] }), 'waiting')
  assert.equal(nextStep({ ...base, activities: [{ id: 'a', status: 'published' }] }), 'waiting')
})

test('tagTone traduz os tons para os selos do padrão', () => {
  assert.equal(tagTone('ok'), 'positive')
  assert.equal(tagTone('neg'), 'negative')
  assert.equal(tagTone('muted'), 'neutral')
})

test('mergeInterventions junta Diagnóstico e Letramento por situação, origem e turma', () => {
  const diag = [{ id: 'd1', status: 'active', class_id: 'c1', created_at: '2026-05-01' }, { id: 'd2', status: 'done', class_id: 'c2', created_at: '2026-04-01' }]
  const lit = [
    { id: 'l1', status: 'planejada', class_id: 'c1', created_at: '2026-06-01' },
    { id: 'l2', status: 'em_andamento', class_id: 'c2', created_at: '2026-03-01' },
    { id: 'l3', status: 'concluida', class_id: 'c1', created_at: '2026-02-01' },
  ]
  assert.deepEqual(mergeInterventions(diag, lit).map((i) => i.id), ['l1', 'd1', 'l2'])
  assert.deepEqual(mergeInterventions(diag, lit, { status: 'done' }).map((i) => i.id), ['d2', 'l3'])
  assert.deepEqual(mergeInterventions(diag, lit, { status: 'todas', origin: 'letramento', classId: 'c1' }).map((i) => i.id), ['l1', 'l3'])
  assert.equal(mergeInterventions(diag, lit)[0].origin, 'letramento')
  // Com disciplina escolhida, sem diferenciar maiúsculas; a do Letramento não tem disciplina.
  assert.deepEqual(mergeInterventions(diag.map((d) => ({ ...d, subject: 'Matemática' })), lit, { status: 'todas', subject: 'matemática' }).map((i) => i.id), ['d1', 'd2'])
  assert.equal(mergeInterventions(diag, lit, { status: 'todas', subject: 'Ciências' }).length, 0)
})
