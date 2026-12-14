import { test } from 'node:test'
import assert from 'node:assert/strict'

import { isReturnedPlan, pendingItems } from './appPending.js'

test('isReturnedPlan: só rascunho revisado e fora da fila de aprovação', () => {
  assert.equal(isReturnedPlan({ status: 'draft', awaiting_review: false, review_comment: 'Ajuste o objetivo' }), true)
  assert.equal(isReturnedPlan({ status: 'draft', awaiting_review: true, review_comment: 'x' }), false)
  assert.equal(isReturnedPlan({ status: 'draft', awaiting_review: false }), false)
  assert.equal(isReturnedPlan({ status: 'published', review_comment: 'ok' }), false)
})

test('pendingItems: nada pendente, lista vazia', () => {
  assert.deepEqual(pendingItems({}), [])
  assert.deepEqual(pendingItems({ corrections: [{ status: 'graded' }], plans: [{ status: 'draft' }] }), [])
})

test('pendingItems: conta provas e planos, com singular e plural', () => {
  const one = pendingItems({
    corrections: [{ status: 'pending' }, { status: 'graded' }],
    plans: [{ id: 'p1', status: 'draft', review_comment: 'x' }],
  })
  assert.deepEqual(one.map((i) => i.label), ['1 prova para corrigir', '1 plano devolvido pelo coordenador'])
  assert.equal(one[1].to, '/planos/p1')

  const many = pendingItems({
    corrections: [{ status: 'pending' }, { status: 'pending' }],
    plans: [{ id: 'a', status: 'draft', reviewed_at: 't' }, { id: 'b', status: 'draft', review_comment: 'y' }],
  })
  assert.deepEqual(many.map((i) => i.label), ['2 provas para corrigir', '2 planos devolvidos pelo coordenador'])
  assert.equal(many[0].to, '/correcoes?situacao=pendentes')
  assert.equal(many[1].to, '/planos')
})
