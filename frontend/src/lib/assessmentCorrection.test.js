import { test } from 'node:test'
import assert from 'node:assert/strict'

import { countsText, openBatches, originLabel, problemPages, readingPages, rosterStatus } from './assessmentCorrection.js'

test('situação e origem do aluno', () => {
  assert.equal(rosterStatus({ status: 'review' }).label, 'Discursiva a revisar')
  assert.equal(rosterStatus({}).label, 'Sem entrega')
  assert.equal(originLabel({ submission_id: 's', origin: 'import' }), 'Prova impressa')
  assert.equal(originLabel({ submission_id: 's', origin: 'online' }), 'Pelo app')
  assert.equal(originLabel({}), '')
})

test('folhas com problema: abertas, da turma ou sem turma', () => {
  const batches = [{ pages: [
    { id: '1', status: 'committed', class_id: 'c1' },
    { id: '2', status: 'needs_review', class_id: 'c1' },
    { id: '3', status: 'failed', class_id: '' },
    { id: '4', status: 'needs_review', class_id: 'c2' },
    { id: '5', status: 'queued' },
  ] }]
  assert.deepEqual(problemPages(batches, 'c1').map((p) => p.id), ['2', '3', '5'])
  assert.equal(readingPages(problemPages(batches, 'c1')), true)
  assert.equal(readingPages([{ status: 'failed' }]), false)
})

test('countsText', () => {
  assert.equal(countsText({ students: 35, received: 12, review: 3, pending: 1, graded: 8 }), '12 de 35 entregues · 4 a revisar · 8 corrigidas')
  assert.equal(countsText({ students: 1, received: 0, graded: 0 }), '0 de 1 entregue · 0 corrigidas')
})

test('openBatches: só os lotes com página aberta', () => {
  const list = [{ id: 'a', counts: { committed: 5 } }, { id: 'b', counts: { committed: 1, needs_review: 1 } }, { id: 'c', counts: { queued: 2 } }]
  assert.deepEqual(openBatches(list).map((b) => b.id), ['b', 'c'])
})
