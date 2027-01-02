import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  boardTags, classNames, criteriaNote, evidenceLabel, evidenceRows, historyText, isFlagged, pct, skillBoard, statusInfo,
} from './diagnosis.js'

const sk = (code, status, percent, extra = {}) => ({ skill_code: code, status, percent, questions: 3, assessments: 2, ...extra })

test('rótulos', () => {
  assert.equal(statusInfo('difficulty').label, 'Dificuldade identificada')
  assert.equal(statusInfo('insufficient_evidence').tone, 'muted')
  assert.equal(statusInfo('desconhecido').label, 'desconhecido')
  assert.equal(pct(55.6), '55,6%')
  assert.equal(pct(50), '50%')
  assert.equal(pct(null), '—')
  assert.equal(evidenceLabel({ questions: 1, assessments: 1 }), '1 questão em 1 avaliação')
  assert.equal(evidenceLabel({ questions: 4, assessments: 3 }), '4 questões em 3 avaliações')
  assert.equal(isFlagged('hypothesis'), true)
  assert.equal(isFlagged('insufficient_evidence'), false)
  assert.match(criteriaNote({ min_questions: 3, min_assessments: 2, difficulty_below: 50, hypothesis_below: 70 }),
    /^Evidência suficiente: 3 questões em 2 avaliações\. .*abaixo de 50% .*abaixo de 70% .*nunca sinaliza/)
})

const st = (id, cls, status, percent) => ({ student_id: id, student_name: id, class_id: cls, class_name: `7º ${cls}`, status, percent })

test('quadro: alunos sinalizados, dúvidas e turmas numa linha por habilidade', () => {
  const diagnosis = {
    skills: [sk('CI02', 'adequate', 80), sk('CI01', 'hypothesis', 55), sk('CI03', 'insufficient_evidence', 20), sk('CI04', 'adequate', 90)],
    classes: [
      { class_id: 'A', class_name: '7º A', skills: [sk('CI01', 'adequate', 75, { students: 20 }), sk('CI04', 'adequate', 90)] },
      { class_id: 'B', class_name: '7º B', skills: [sk('CI01', 'difficulty', 30, { students: 3 })] },
    ],
  }
  const attention = {
    groups: [{ skill_code: 'CI01', description: 'd', difficulty: 2, hypothesis: 1, students: [st('ana', 'A', 'hypothesis', 60), st('bia', 'B', 'difficulty', 10), st('leo', 'B', 'difficulty', 20)] }],
    investigate: [{ skill_code: 'CI01', students: [st('ana', 'A', 'hypothesis', 60)] }, { skill_code: 'CI03', students: [st('leo', 'B', 'insufficient_evidence', 20)] }],
  }
  const { flagged, others } = skillBoard(diagnosis, attention)
  assert.deepEqual(flagged.map((x) => x.skill_code), ['CI01', 'CI03'])
  // A turma com mais alunos em dificuldade primeiro, com o acerto dela.
  assert.deepEqual(flagged[0].classes.map((c) => [c.id, c.percent, c.size, c.students.length, c.doubts.length]), [['B', 30, 3, 2, 0], ['A', 75, 20, 1, 1]])
  assert.deepEqual(boardTags(flagged[0]).map((t) => t.text), ['2 com dificuldade', '1 em hipótese'])
  assert.deepEqual(boardTags(flagged[1]).map((t) => t.text), ['1 a investigar'])
  assert.deepEqual(others.map((x) => x.skill_code), ['CI02', 'CI04'])
})

test('quadro sem alunos (administração): vale a situação das turmas', () => {
  const diagnosis = {
    skills: [sk('CI01', 'adequate', 75), sk('CI02', 'adequate', 90)],
    classes: [{ class_id: 'A', class_name: '7º A', skills: [sk('CI01', 'difficulty', 30), sk('CI02', 'adequate', 90)] }],
  }
  const { flagged, others } = skillBoard(diagnosis, null)
  assert.deepEqual(boardTags(flagged[0]).map((t) => t.text), ['1 turma com dificuldade'])
  assert.deepEqual(others.map((x) => x.skill_code), ['CI02'])
  assert.deepEqual(skillBoard(null, null), { flagged: [], others: [] })
})

test('textos das linhas', () => {
  const cls = ['6º A', '6º B', '7º A', '7º B'].map((name) => ({ name }))
  assert.equal(classNames(cls.slice(0, 2)), '6º A e 6º B')
  assert.equal(classNames(cls), '6º A, 6º B e mais 2')
  const student = { history: [
    { period: { name: '1º bimestre' }, skills: [sk('CI01', 'difficulty', 40)] },
    { period: { name: '2º bimestre' }, skills: [sk('CI01', 'hypothesis', 62.5), sk('MA01', 'adequate', 90)] },
  ] }
  assert.equal(historyText(student, 'CI01'), '1º bimestre 40% → 2º bimestre 62,5%')
  assert.equal(historyText(student, 'MA01'), '')
  assert.equal(historyText(null, 'CI01'), '')
})

test('evidências com o título da avaliação e a questão na posição da prova', () => {
  const skill = { evidence: [
    { assessment_id: 'C1', item_index: 0, points: 1, max: 4, students: 2 },
    { assessment_id: 'X', item_index: 2, points: 0, max: 0, students: 1 },
  ] }
  const rows = evidenceRows(skill, [{ id: 'C1', title: 'Prova de ecossistemas', subject: 'Ciências' }])
  assert.equal(rows[0].title, 'Prova de ecossistemas')
  assert.equal(rows[0].question, 'Questão 1')
  assert.equal(rows[0].percent, 25)
  assert.equal(rows[1].title, 'Avaliação removida')
  assert.equal(rows[1].question, 'Questão 3')
  assert.equal(rows[1].percent, null)
  assert.deepEqual(evidenceRows(null), [])
})

test('abas de disciplina do diagnóstico', async () => {
  const { subjectTabs, activeSubject } = await import('./diagnosis.js')
  const classes = [
    { id: 'c1', my_subjects: ['Português', 'Matemática'], subjects: ['Português', 'Matemática', 'História'] },
    { id: 'c2', my_subjects: [' matemática ', 'Ciências'] },
    { id: 'c3', subjects: ['Geografia'] },
    { id: 'c4', my_subjects: [] },
  ]
  // Sem turma: todas as turmas, my_subjects antes de subjects, sem repetir.
  assert.deepEqual(subjectTabs(classes), ['Ciências', 'Geografia', 'Matemática', 'Português'])
  // Com turma: só as dela.
  assert.deepEqual(subjectTabs(classes, 'c2'), ['Ciências', 'matemática'])
  assert.deepEqual(subjectTabs(classes, 'c4'), [])
  assert.deepEqual(subjectTabs(classes, 'sumiu'), [])
  assert.deepEqual(subjectTabs(), [])

  const tabs = ['Ciências', 'Matemática']
  assert.equal(activeSubject(tabs, 'matemática'), 'Matemática')
  assert.equal(activeSubject(tabs, 'Artes'), 'Ciências')
  assert.equal(activeSubject(tabs, ''), 'Ciências')
  assert.equal(activeSubject([], 'Artes'), '')

  const { nextSubjectToTry } = await import('./diagnosis.js')
  assert.equal(nextSubjectToTry(['A', 'B'], 'A', { facts_considered: 0 }), 'B')
  assert.equal(nextSubjectToTry(['A', 'B'], 'B', { facts_considered: 0 }), '')
  assert.equal(nextSubjectToTry(['A', 'B'], 'A', { facts_considered: 3 }), '')
  assert.equal(nextSubjectToTry(['A', 'B'], 'A', { groups: [], students: [{}] }), '')
  assert.equal(nextSubjectToTry(['A', 'B'], 'A', null), '')
})
