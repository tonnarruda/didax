import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  PLAN_AI_ACTIONS,
  PLAN_EDITOR_TABS,
  adaptKind,
  planEditorReadOnly,
  planMetaLine,
  planSaveBody,
  tabQuickActions,
} from './planEditor.js'

test('abas do editor seguem a ordem do legado', () => {
  assert.deepEqual(PLAN_EDITOR_TABS.map((tab) => tab.label), [
    'Visão geral',
    'Roteiro da aula',
    'Avaliação',
    'Materiais e anexos',
  ])
})

test('linha de metadados junta disciplina, série e duração', () => {
  assert.equal(planMetaLine({ subject: 'Matemática', grade: '5º ano', duration_minutes: 50 }), 'Matemática · 5º ano · 50 min')
  assert.equal(planMetaLine({}), '—')
})

test('diretor, arquivado e lixeira deixam o editor somente leitura', () => {
  assert.equal(planEditorReadOnly({ role: 'diretor', status: 'draft' }), true)
  assert.equal(planEditorReadOnly({ role: 'professor', status: 'archived' }), true)
  assert.equal(planEditorReadOnly({ role: 'professor', status: 'trashed' }), true)
  assert.equal(planEditorReadOnly({ role: 'professor', status: 'draft' }), false)
  assert.equal(planEditorReadOnly({ role: 'coordenador', support: true, status: 'published' }), false)
})

test('corpo de salvamento envia só os campos da API', () => {
  const body = planSaveBody({
    title: 'Frações',
    subject: 'Matemática',
    grade: '5º ano',
    class_ids: ['c1'],
    duration_minutes: 50,
    content: { objectives: ['Identificar meios'], syllabus: 'Metade' },
    extra: true,
  })
  assert.deepEqual(Object.keys(body).sort(), ['class_ids', 'content', 'duration_minutes', 'grade', 'subject', 'title'])
  assert.equal(body.title, 'Frações')
  assert.deepEqual(body.content.objectives, ['Identificar meios'])
})

test('ações rápidas do Tuco mudam com a aba', () => {
  assert.deepEqual(tabQuickActions('visao'), ['adapt_asd', 'adapt_adhd', 'simplify', 'insert_dynamic'])
  assert.deepEqual(tabQuickActions('roteiro'), ['adapt_asd', 'adapt_adhd', 'insert_dynamic', 'shorten'])
  assert.deepEqual(tabQuickActions('avaliacao'), ['generate_rubric', 'generate_exercises', 'generate_assessment'])
  assert.ok(PLAN_AI_ACTIONS.some((item) => item.action === 'rewrite'))
  assert.ok(PLAN_AI_ACTIONS.some((item) => item.action === 'generate_slides'))
  assert.equal(adaptKind('adapt_adhd'), 'adhd')
  assert.equal(adaptKind('adapt_asd'), 'asd')
  assert.equal(adaptKind('simplify'), '')
})
