import assert from 'node:assert/strict'
import { test } from 'node:test'

import { draftBlocker, draftKey, draftPayload } from './assessmentDraft.js'

const base = {
  title: 'Prova 1', subject: 'Português', grade: '9º ano', class_ids: ['c1'], student_ids: [],
  rubric: '', kind: 'prova', counts_override: null, shuffle_items: false, period_id: '',
  items: [{ prompt: 'Q1', type: 'mcq', choices: ['A', 'B'], answer: 'B', points: '2' }],
}

test('corpo do PUT leva a turma, o peso como número e omite período vazio', () => {
  const body = draftPayload(base)
  assert.deepEqual(body.class_ids, ['c1'])
  assert.equal(body.items[0].points, 2)
  assert.equal('period_id' in body, false)
  assert.equal(draftPayload({ ...base, period_id: 'b1' }).period_id, 'b1')
})

test('a chave muda quando a turma muda e é estável sem mudança', () => {
  assert.equal(draftKey(base), draftKey({ ...base }))
  assert.notEqual(draftKey(base), draftKey({ ...base, class_ids: [] }))
  assert.equal(draftKey(null), '')
})

test('rascunho completo pode salvar', () => {
  assert.equal(draftBlocker(base), '')
  assert.equal(draftBlocker({ ...base, items: [] }), '')
  assert.equal(draftBlocker({ ...base, items: [{ prompt: 'Aberta', type: 'open', points: 1 }] }), '')
})

test('o que o servidor recusa segura o salvamento com o motivo', () => {
  assert.match(draftBlocker({ ...base, title: '  ' }), /título/)
  assert.match(draftBlocker({ ...base, class_ids: [], student_ids: ['s1'] }), /turma/)
  assert.match(draftBlocker({ ...base, items: [...base.items, { prompt: '', type: 'open', points: 1 }] }), /questão 2/)
  assert.match(draftBlocker({ ...base, items: [{ ...base.items[0], points: 0 }] }), /peso/)
  assert.match(draftBlocker({ ...base, items: [{ ...base.items[0], answer: 'C' }] }), /gabarito da questão 1/)
  assert.match(draftBlocker({ ...base, items: [{ ...base.items[0], choices: ['A', ' '] }] }), /alternativas/)
})

test('falsificação: questão aberta sem gabarito não bloqueia', () => {
  assert.equal(draftBlocker({ ...base, items: [{ prompt: 'Explique', type: 'open', answer: '', points: 1 }] }), '')
})
