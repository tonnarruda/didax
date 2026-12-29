import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  attentionSummary, classSkillRows, criteriaNote, recurrenceLabel, skillsPreview, evidenceLabel, evidenceRows, historyRows, isFlagged, pct, sharedDifficulties, statusCounts, statusInfo,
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

test('contagem por situação', () => {
  assert.deepEqual(statusCounts([sk('A', 'difficulty'), sk('B', 'difficulty'), sk('C', 'adequate')]),
    { difficulty: 2, hypothesis: 0, insufficient_evidence: 0, adequate: 1 })
})

test('escola: turmas com a mesma dificuldade, da mais espalhada', () => {
  const data = {
    skills: [sk('CI01', 'hypothesis', 55), sk('CI02', 'difficulty', 40), sk('CI03', 'adequate', 90)],
    classes: [
      { class_id: 'b', class_name: '7º B', skills: [sk('CI01', 'difficulty', 30), sk('CI02', 'difficulty', 40), sk('CI03', 'adequate', 90)] },
      { class_id: 'a', class_name: '7º A', skills: [sk('CI01', 'difficulty', 20), sk('CI02', 'insufficient_evidence', 10)] },
      { class_id: 'c', class_name: '7º C', skills: [sk('CI01', 'hypothesis', 60)] },
    ],
  }
  const rows = sharedDifficulties(data)
  assert.deepEqual(rows.map((r) => r.skill.skill_code), ['CI01', 'CI02'])
  assert.deepEqual(rows[0].difficulty.map((c) => c.name), ['7º A', '7º B'])
  assert.deepEqual(rows[0].hypothesis.map((c) => c.name), ['7º C'])
  // Insuficiente numa turma não conta como dificuldade dela.
  assert.deepEqual(rows[1].difficulty.map((c) => c.name), ['7º B'])
  assert.deepEqual(sharedDifficulties(null), [])
})

test('turma: alunos sinalizados por habilidade, na ordem da API', () => {
  const data = {
    skills: [sk('CI01', 'hypothesis', 50), sk('CI02', 'adequate', 80)],
    students: [
      { student_id: 's2', student_name: 'Bia', skills: [sk('CI01', 'difficulty', 0), sk('CI02', 'adequate', 100)] },
      { student_id: 's1', student_name: 'Ana', skills: [sk('CI01', 'difficulty', 10)] },
      { student_id: 's3', student_name: '', skills: [sk('CI01', 'hypothesis', 60)] },
    ],
  }
  const rows = classSkillRows(data)
  assert.deepEqual(rows.map((r) => r.skill.skill_code), ['CI01', 'CI02'])
  assert.deepEqual(rows[0].difficulty.map((s) => s.name), ['Ana', 'Bia'])
  assert.deepEqual(rows[0].hypothesis.map((s) => s.name), ['Aluno sem nome'])
  assert.deepEqual(rows[1].difficulty, [])
})

test('aluno: histórico por período, com buraco onde a habilidade não foi avaliada', () => {
  const student = {
    skills: [sk('CI01', 'difficulty', 0), sk('MA01', 'insufficient_evidence', 50)],
    history: [
      { period: { id: '2026-1', name: '1º bimestre' }, skills: [sk('CI01', 'insufficient_evidence', 0)] },
      { period: { id: '2026-2', name: '2º bimestre' }, skills: [sk('CI01', 'insufficient_evidence', 0), sk('MA01', 'insufficient_evidence', 50)] },
    ],
  }
  const { periods, rows } = historyRows(student)
  assert.deepEqual(periods.map((p) => p.name), ['1º bimestre', '2º bimestre'])
  assert.equal(rows[1].skill.skill_code, 'MA01')
  assert.equal(rows[1].cells[0], null)
  assert.equal(rows[1].cells[1].percent, 50)
  assert.deepEqual(historyRows(null), { periods: [], rows: [] })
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

test('alunos com dificuldade ou hipótese: recorrência, prévia das habilidades e resumo', () => {
  assert.equal(recurrenceLabel(3, 1), 'em dificuldade em 3 habilidades e em hipótese em 1 habilidade')
  assert.equal(recurrenceLabel(0, 2), 'em hipótese em 2 habilidades')
  assert.equal(recurrenceLabel(1, 0), 'em dificuldade em 1 habilidade')
  assert.equal(recurrenceLabel(), '')
  assert.deepEqual(skillsPreview(['A', 'B', 'C', 'D', 'E', 'F'], 4), { shown: ['A', 'B', 'C', 'D'], more: 2 })
  assert.deepEqual(skillsPreview(['A']), { shown: ['A'], more: 0 })
  assert.equal(attentionSummary({ students: [{}, {}], students_considered: 30 }), '2 de 30 alunos com correção têm dificuldade ou hipótese neste recorte.')
  assert.equal(attentionSummary({ students: [{}], students_considered: 1 }), '1 de 1 aluno com correção tem dificuldade ou hipótese neste recorte.')
  assert.equal(attentionSummary({ students: [], students_considered: 5 }), 'Nenhum dos 5 alunos com correção tem dificuldade ou hipótese neste recorte.')
  assert.equal(attentionSummary({ students: [], students_considered: 0 }), 'Nenhum aluno com correção neste recorte.')
  // Com o filtro "Só dificuldade identificada", a frase não fala em hipótese.
  assert.equal(attentionSummary({ students: [{}], students_considered: 30 }, true), '1 de 30 alunos com correção tem dificuldade identificada neste recorte.')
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
})
