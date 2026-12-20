import { test } from 'node:test'
import assert from 'node:assert/strict'

import { REPORT_TABS, diagnosisViews, formatScore, reportCardRows, reportTab, summaryRows } from './reports.js'

test('relatórios usam as abas do legado', () => {
  assert.deepEqual(REPORT_TABS.map((tab) => tab.id), [
    'turma', 'disciplina', 'aluno', 'avaliacao', 'professor', 'evolucao', 'comparativo', 'bncc',
  ])
  assert.equal(reportTab('aluno').id, 'aluno')
  assert.equal(reportTab('xyz').id, 'turma')
})

test('diagnóstico usa as visões do legado', () => {
  assert.deepEqual(diagnosisViews('professor').map((view) => view.id), ['escola', 'atencao', 'turma', 'aluno'])
  assert.equal(diagnosisViews('coordenador')[0].label, 'Escola')
  assert.equal(diagnosisViews('professor')[0].label, 'Minhas turmas')
})

test('resumo do relatório vira linhas por aba', () => {
  const summary = {
    classes: [{ class_id: 'c1', name: '5º A', average: 4, graded: 1, attention: 1 }],
    subjects: [{ id: 'Matemática', name: 'Matemática', average: 4, graded: 1 }],
    students: [{ id: 's1', name: 'Aluno Demo', average: 4, graded: 1 }],
    assessments: [{ id: 'a1', name: 'Frações', average: 4, graded: 1 }],
    teachers: [{ id: 'u1', name: 'Ana', average: 4, graded: 1 }],
  }
  assert.equal(summaryRows('turma', summary)[0].name, '5º A')
  assert.equal(summaryRows('disciplina', summary)[0].name, 'Matemática')
  assert.equal(summaryRows('aluno', summary)[0].attention, true)
  assert.equal(summaryRows('avaliacao', summary)[0].name, 'Frações')
  assert.equal(summaryRows('professor', summary)[0].name, 'Ana')
  assert.equal(formatScore(4), '4,0')
})

test('boletim esconde a nota enquanto o período está aberto', () => {
  const rows = reportCardRows({
    subjects: [
      { subject: 'Matemática', class: '5º A', grade: null, status: 'em andamento' },
      { subject: 'Português', class: '5º A', grade: 8, status: 'fechado' },
    ],
  })
  assert.equal(rows[0].grade, 'em andamento')
  assert.equal(rows[1].grade, '8,0')
})
