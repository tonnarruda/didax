import assert from 'node:assert/strict'
import { test } from 'node:test'

import { REMOVE, attemptStatus, bareWord, editsToSend, incomplete, preview, wordOptions } from './readingReview.js'

const al = [
  { op: 'correta', ref: 'avô.', read: 'avó', accent_doubt: true },
  { op: 'adicao', read: 'acanou' },
  { op: 'omissao', ref: 'canoa' },
  { op: 'substituicao', ref: 'pescava', read: 'pecava' },
  { op: 'correta', ref: 'era', read: 'era' },
]

test('opções: palavra do texto não pode ser tirada; palavra a mais não pode virar correta', () => {
  assert.deepEqual(wordOptions(al[0]).map(([v]) => v), ['correta', 'substituicao', 'omissao'])
  assert.deepEqual(wordOptions(al[1]).map(([v]) => v), ['adicao', 'repeticao', 'autocorrecao', REMOVE])
})

test('só envia o que muda; confirmar dúvida de acento é mudança', () => {
  const edits = {
    0: { op: 'correta', read: '' },
    1: { op: REMOVE, read: '' },
    3: { op: 'substituicao', read: ' pecava ' },
    4: { op: 'correta', read: '' },
  }
  assert.deepEqual(editsToSend(al, edits), [
    { index: 0, op: 'correta', read: '' },
    { index: 1, op: REMOVE, read: '' },
  ])
  assert.deepEqual(editsToSend(al, { 3: { op: 'substituicao', read: ' pegava ' } }), [{ index: 3, op: 'substituicao', read: 'pegava' }])
})

test('a palavra ouvida vem sem pontuação, com acento e hífen', () => {
  assert.equal(bareWord('avó,'), 'avó')
  assert.equal(bareWord('“guarda-chuva”.'), 'guarda-chuva')
  assert.equal(bareWord(undefined), '')
})

test('troca sem palavra lida fica incompleta', () => {
  assert.equal(incomplete({ 0: { op: 'substituicao', read: ' ' } }), true)
  assert.equal(incomplete({ 0: { op: 'omissao', read: '' } }), false)
})

test('prévia tira a dúvida de acento da palavra corrigida', () => {
  assert.deepEqual(preview(al[0], { op: 'correta', read: '' }), { op: 'correta', ref: 'avô.', read: 'avô.' })
  assert.equal(preview(al[2], undefined), al[2])
})

test('situação na lista do professor', () => {
  assert.equal(attemptStatus({ status: 'submitted' }), 'Enviada')
  assert.equal(attemptStatus({ status: 'submitted', reanalyzing: true }), 'Analisando de novo')
  assert.equal(attemptStatus({ status: 'in_progress', rerecording: true }), 'Aguardando nova gravação')
})
