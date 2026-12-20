import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  canEditPlans,
  canReviewPlans,
  filterPlans,
  planCardMeta,
  planListTabs,
  planSkillCodes,
  planStatus,
  planStatusLabel,
  planSummary,
} from './plans.js'

test('professor e coordenação editam plano; diretor só lê', () => {
  assert.equal(canEditPlans('professor'), true)
  assert.equal(canEditPlans('coordenador'), true)
  assert.equal(canEditPlans('diretor'), false)
  assert.equal(canEditPlans('aluno'), false)
})

test('só coordenação e administração aprovam', () => {
  assert.equal(canReviewPlans('coordenador'), true)
  assert.equal(canReviewPlans('administrador'), true)
  assert.equal(canReviewPlans('professor'), false)
})

test('rótulo do status do plano', () => {
  assert.equal(planStatusLabel('draft'), 'Rascunho')
  assert.equal(planStatusLabel('published'), 'Publicado')
  assert.equal(planStatusLabel('archived'), 'Arquivado')
  assert.equal(planStatusLabel('trashed'), 'Na lixeira')
  assert.deepEqual(planStatus({ status: 'draft', awaiting_review: true }), { label: 'Em aprovação', tone: 'warning' })
  assert.deepEqual(planStatus({ status: 'published' }), { label: 'Publicado', tone: 'positive' })
})

test('abas da lista de planos seguem o legado', () => {
  assert.deepEqual(planListTabs('professor').map((tab) => tab.id), [
    'todos', 'rascunhos', 'publicados', 'compartilhados', 'arquivados', 'lixeira',
  ])
  assert.deepEqual(planListTabs('coordenador').map((tab) => tab.label), [
    'Todos', 'Em aprovação', 'Publicados',
  ])
})

test('filtro da lista de planos usa aba, busca e favorito', () => {
  const items = [
    { id: '1', title: 'Frações', status: 'draft', favorite: true, subject: 'Matemática' },
    { id: '2', title: 'Leitura', status: 'published', favorite: false, subject: 'Português' },
  ]
  assert.equal(filterPlans(items, { tab: 'rascunhos' }).length, 1)
  assert.equal(filterPlans(items, { q: 'fra' })[0].id, '1')
  assert.equal(filterPlans(items, { favorite: true })[0].id, '1')
  assert.equal(filterPlans(items, { tab: 'publicados', subject: 'Português' })[0].id, '2')
})

test('cartão do plano mostra BNCC, turma e resumo da lista', () => {
  const plan = {
    id: '1',
    title: 'Frações',
    subject: 'Matemática',
    grade: '5º ano',
    duration_minutes: 50,
    class_ids: ['c1'],
    origin: 'ai',
    updated_at: '2026-12-19T12:00:00Z',
    content: { skills: [{ code: 'EF05MA03' }, { code: 'EF05MA03' }, { code: '' }] },
  }
  assert.deepEqual(planSkillCodes(plan), ['EF05MA03'])
  assert.deepEqual(planCardMeta(plan, (id) => (id === 'c1' ? '5º A' : '')), ['Matemática', '5º ano', '50 min', '5º A'])
  const summary = planSummary([plan, { origin: 'manual', updated_at: '2026-12-19T12:00:00Z' }], new Date('2026-12-19T15:00:00Z'))
  assert.equal(summary.total, 2)
  assert.equal(summary.createdThisMonth, 2)
  assert.equal(summary.byAI, 1)
})

test('busca do plano acha código BNCC e aceita vários filtros', () => {
  const items = [
    { id: '1', title: 'Frações', status: 'draft', subject: 'Matemática', grade: '5º ano', class_ids: ['c1'], content: { skills: [{ code: 'EF05MA03' }] } },
    { id: '2', title: 'Leitura', status: 'draft', subject: 'Português', grade: '6º ano', class_ids: ['c2'], content: { skills: [] } },
  ]
  assert.equal(filterPlans(items, { q: 'ef05ma03' })[0].id, '1')
  assert.deepEqual(filterPlans(items, { subject: ['Matemática', 'Português'] }).map((item) => item.id), ['1', '2'])
  assert.deepEqual(filterPlans(items, { grade: ['6º ano'], class_id: ['c2'] }).map((item) => item.id), ['2'])
})

test('filtro da lista de planos usa origem, tipo e turma como o legado', () => {
  const items = [
    { id: '1', title: 'Frações', status: 'draft', origin: 'ai', kind: 'aula', class_ids: ['c1'] },
    { id: '2', title: 'Anual', status: 'draft', origin: 'manual', kind: 'anual', class_ids: ['c2'] },
    { id: '3', title: 'Cópia', status: 'draft', origin: 'duplicate', class_ids: ['c1'] },
  ]
  assert.equal(filterPlans(items, { origin: 'ai' })[0].id, '1')
  assert.equal(filterPlans(items, { kind: 'anual' })[0].id, '2')
  assert.equal(filterPlans(items, { kind: 'aula' }).map((item) => item.id).join(','), '1,3')
  assert.deepEqual(filterPlans(items, { class_id: 'c1' }).map((item) => item.id), ['1', '3'])
})
