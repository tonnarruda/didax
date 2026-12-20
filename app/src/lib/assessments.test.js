import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  applicationLabel,
  assessmentListTabs,
  assessmentStatusLabel,
  canManageAssessments,
  canReadAssessments,
  canTakeAssessment,
  assessmentEditorMeta,
  assessmentListMeta,
  filterAssessments,
} from './assessments.js'

test('professor e coordenação gerenciam avaliação; diretor lê; aluno responde', () => {
  assert.equal(canManageAssessments('professor'), true)
  assert.equal(canManageAssessments('coordenador'), true)
  assert.equal(canManageAssessments('diretor'), false)
  assert.equal(canReadAssessments('diretor'), true)
  assert.equal(canTakeAssessment('aluno'), true)
  assert.equal(canTakeAssessment('professor'), false)
})

test('rótulos de situação e aplicação', () => {
  assert.equal(assessmentStatusLabel('draft'), 'Rascunho')
  assert.equal(assessmentStatusLabel('published'), 'Publicada')
  assert.equal(applicationLabel('digital'), 'Digital')
  assert.equal(applicationLabel('print'), 'Impressa')
  assert.equal(applicationLabel('hybrid'), 'Híbrida')
})

test('lista de avaliações usa abas e linhas como o legado', () => {
  assert.deepEqual(assessmentListTabs('professor').map((tab) => tab.id), [
    'todas', 'rascunhos', 'publicadas', 'arquivadas',
  ])
  assert.deepEqual(assessmentListTabs('aluno'), [])
})

test('filtro da lista de avaliações usa busca, disciplina e aba', () => {
  const items = [
    { id: 'a', title: 'Prova de frações', status: 'draft', subject: 'Matemática', grade: '5º ano' },
    { id: 'b', title: 'Leitura', status: 'published', subject: 'Português', grade: '5º ano' },
  ]
  assert.equal(filterAssessments(items, { tab: 'rascunhos' })[0].id, 'a')
  assert.equal(filterAssessments(items, { q: 'leitura' })[0].id, 'b')
  assert.equal(filterAssessments(items, { subject: 'Matemática', grade: '5º ano' }).length, 1)
})

test('linha da lista e cabeçalho do editor seguem o legado', () => {
  const exam = {
    subject: 'Matemática',
    grade: '5º ano',
    items: [{ points: 1 }, { points: 1.5 }],
  }
  assert.equal(assessmentListMeta(exam, ['5º A']), 'Prova · Matemática · 5º ano · 5º A')
  assert.equal(assessmentEditorMeta(exam, ['5º A']), 'Prova · Matemática · 5º ano · Turma 5º A · 2 questões · 2,5 pontos')
  assert.equal(assessmentListMeta({ subject: 'Português', grade: '4º ano', items: [] }, []), 'Prova · Português · 4º ano')
})
