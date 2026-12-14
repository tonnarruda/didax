import { test } from 'node:test'
import assert from 'node:assert/strict'

import { appDetail, backAction } from './appNav.js'

test('appDetail: telas das abas não têm voltar', () => {
  for (const p of ['/', '/planos', '/avaliacoes', '/correcoes']) assert.equal(appDetail(p), null, p)
})

test('appDetail: detalhe volta para a lista certa', () => {
  assert.deepEqual(appDetail('/planos/abc'), { title: 'Plano de aula', back: '/planos' })
  assert.deepEqual(appDetail('/planos/novo'), { title: 'Novo plano', back: '/planos' })
  assert.deepEqual(appDetail('/avaliacoes/ast_1'), { title: 'Avaliação', back: '/avaliacoes' })
  assert.deepEqual(appDetail('/avaliacoes/novo'), { title: 'Nova avaliação', back: '/avaliacoes' })
  assert.deepEqual(appDetail('/correcoes/lotes/l1'), { title: 'Lote de correção', back: '/correcoes' })
  assert.deepEqual(appDetail('/ia-didax'), { title: 'Tuco', back: '/' })
})

test('backAction: sai do app no Início, volta no histórico, senão vai à tela-mãe', () => {
  assert.deepEqual(backAction('/', 3), { type: 'exit' })
  assert.deepEqual(backAction('/planos/abc', 2), { type: 'history' })
  assert.deepEqual(backAction('/planos/abc', 0), { type: 'go', to: '/planos' })
  assert.deepEqual(backAction('/planos', 0), { type: 'go', to: '/' })
})
