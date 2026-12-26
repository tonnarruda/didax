import assert from 'node:assert/strict'
import { test } from 'node:test'

import { REMOVE, attemptStatus, bareWord, clipOf, editsToSend, incomplete, legendOf, nextInQueue, preview, sampleSummary, waitingFor, wordNotes, wordOptions } from './readingReview.js'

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

test('tempo de espera e resumo da amostra', () => {
  const now = Date.parse('2026-12-25T12:00:00Z')
  assert.equal(waitingFor('2026-12-25T10:00:00Z', now), 'há menos de 1 dia')
  assert.equal(waitingFor('2026-12-24T10:00:00Z', now), 'há 1 dia')
  assert.equal(waitingFor('2026-12-15T10:00:00Z', now), 'há 10 dias')
  assert.equal(sampleSummary({ undrawn: 0, done: 0 }), 'Nenhuma leitura aprovada nova para sortear.')
  assert.equal(sampleSummary({ undrawn: 1, done: 2, expired: 1, dropped: 0 }), '1 leitura aprovada ainda não passou por sorteio. 2 conferidas. 1 aprovada ficou sem sorteio e já não tem áudio para ouvir.')
})

test('trecho: folga em volta da palavra; pulada toca da vizinha anterior à seguinte', () => {
  const w = (start, end) => ({ op: 'correta', ref: 'x', start, end })
  const gone = { op: 'omissao', ref: 'y' }
  const words = [w(0, 0.5), w(1, 1.5), gone, gone, w(2, 2.5)]
  assert.deepEqual(clipOf(words, 0), { from: 0, to: 0.9 })
  assert.deepEqual(clipOf(words, 1), { from: 0.6, to: 1.9 })
  assert.deepEqual(clipOf(words, 2), { from: 0.6, to: 2.9 })
  assert.deepEqual(clipOf(words, 3), { from: 0.6, to: 2.9 })
  assert.deepEqual(clipOf([w(1, 2), gone], 1), { from: 0.6, to: 3.5 })
  assert.deepEqual(clipOf([gone, w(1, 2)], 0), { from: 0, to: 2.4 })
  assert.equal(clipOf([gone, { op: 'correta', ref: 'z' }], 1), null) // leitura antiga, sem tempo
})

test('marcação em texto e legenda só do que aparece', () => {
  assert.equal(wordNotes(al[0]), 'confira o acento: o sistema ouviu “avó”')
  assert.equal(wordNotes({ ...al[3], hesitation: true, low_recognition: true }), 'leu “pecava”; pausa longa antes desta palavra; o sistema não ouviu bem')
  assert.deepEqual(legendOf([al[4]]), [])
  assert.deepEqual(legendOf([al[2], { op: 'autocorrecao', read: 'pe' }, al[0]]).map(([op]) => op), ['omissao', 'repeticao', 'accent'])
})

test('próxima da fila: segue a ordem, dá a volta e nunca repete a atual', () => {
  const q = ['a', 'b', 'c'].map((attempt_id) => ({ attempt_id }))
  assert.equal(nextInQueue(q, 'a').attempt_id, 'b')
  assert.equal(nextInQueue(q, 'c').attempt_id, 'a')
  assert.equal(nextInQueue(q, 'decidida').attempt_id, 'a')
  assert.equal(nextInQueue([q[0]], 'a'), null)
  assert.equal(nextInQueue(undefined, 'a'), null)
})
