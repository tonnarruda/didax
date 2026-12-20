import { test } from 'node:test'
import assert from 'node:assert/strict'

import { canManageQuestions, filterQuestions, questionListTabs, questionTypeLabel } from './questions.js'

test('professor e coordenação gerenciam o banco; diretor e aluno não', () => {
  assert.equal(canManageQuestions('professor'), true)
  assert.equal(canManageQuestions('coordenador'), true)
  assert.equal(canManageQuestions('administrador'), true)
  assert.equal(canManageQuestions('diretor'), false)
  assert.equal(canManageQuestions('aluno'), false)
})

test('rótulo do tipo de questão', () => {
  assert.equal(questionTypeLabel('mcq'), 'Múltipla escolha')
  assert.equal(questionTypeLabel('open'), 'Discursiva')
  assert.equal(questionTypeLabel('true_false'), 'Verdadeiro ou falso')
})

test('abas do banco seguem o legado', () => {
  assert.deepEqual(questionListTabs().map((tab) => tab.label), ['Todas', 'Sem habilidade BNCC'])
})

test('filtro do banco usa aba, tipo e busca', () => {
  const items = [
    { id: '1', prompt: 'Quanto é 1/2?', type: 'mcq', skill_codes: ['EF05MA03'] },
    { id: '2', prompt: 'Explique o terço', type: 'open', skill_codes: [] },
  ]
  assert.equal(filterQuestions(items, { tab: 'sem-bncc' })[0].id, '2')
  assert.equal(filterQuestions(items, { type: 'mcq' })[0].id, '1')
  assert.equal(filterQuestions(items, { q: 'terço' })[0].id, '2')
})
