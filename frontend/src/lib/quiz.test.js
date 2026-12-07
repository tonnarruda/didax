import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  addChoice, applyTimeToAll, blankQuestion, changeType, cleanCode, clockOffset, createSSEParser,
  distributionPercents, duplicateQuestion, formatCode, markCorrect, moveQuestion, problemText,
  problemsByQuestion, reconnectDelay, removeChoice, removeQuestion, secondsLeft, toPayload, typeChangeLosesText,
} from './quiz.js'

test('QZ-02: tipos e alternativas', () => {
  const q = blankQuestion()
  assert.notEqual(q.id, blankQuestion().id, 'cada pergunta nova tem ID próprio')
  assert.equal(q.choices.length, 4)
  const tf = changeType({ ...q, choices: ['a', 'b', 'c', 'd'] }, 'true_false')
  assert.deepEqual(tf.choices, ['Verdadeiro', 'Falso'])
  assert.equal(tf.correct, 0)
  const poll = changeType(q, 'poll')
  assert.equal(poll.correct, null)
  assert.equal(markCorrect(poll, 1).correct, null, 'enquete não tem correta')
  assert.equal(changeType(tf, 'quiz').choices.length, 4)
})

test('QZ-03: trocar para V/F avisa quando apaga texto', () => {
  assert.equal(typeChangeLosesText({ type: 'quiz', choices: ['x', '', '', ''] }, 'true_false'), true)
  assert.equal(typeChangeLosesText({ type: 'quiz', choices: ['', '', '', ''] }, 'true_false'), false)
  assert.equal(typeChangeLosesText({ type: 'quiz', choices: ['x', 'y'] }, 'poll'), false)
})

test('QZ-02: alternativas entre 2 e 4, a correta acompanha a remoção', () => {
  let q = { type: 'quiz', choices: ['a', 'b', 'c'], correct: 2 }
  q = removeChoice(q, 0)
  assert.deepEqual(q.choices, ['b', 'c'])
  assert.equal(q.correct, 1)
  assert.equal(removeChoice(q, 0).choices.length, 2, 'não fica com menos de 2')
  assert.equal(addChoice(addChoice(addChoice(q))).choices.length, 4, 'não passa de 4')
  assert.equal(removeChoice({ type: 'quiz', choices: ['a', 'b', 'c'], correct: 1 }, 1).correct, 0)
})

test('QZ-03: lista de perguntas', () => {
  const qs = [{ id: 'a', choices: [] }, { id: 'b', choices: [] }, { id: 'c', choices: [] }]
  assert.deepEqual(moveQuestion(qs, 0, 2).map((q) => q.id), ['b', 'c', 'a'])
  assert.equal(moveQuestion(qs, 0, -1), qs)
  const dup = duplicateQuestion(qs, 0)
  assert.equal(dup.length, 4)
  assert.ok(dup[1].id.startsWith('qq_c') && dup[1].id !== dup[0].id, 'a cópia ganha ID novo')
  assert.equal(removeQuestion([qs[0]], 0).length, 1, 'não remove a última')
  assert.ok(applyTimeToAll(qs, 30).every((q) => q.time_limit === 30))
})

test('QZ-03: problemas do servidor por pergunta', () => {
  const by = problemsByQuestion([{ question: 0, field: 'prompt' }, { question: 0, field: 'choices[1]' }, { question: -1, field: 'questions' }])
  assert.deepEqual(by[0], ['prompt', 'choices[1]'])
  assert.equal(problemText(by[0]), 'falta o enunciado; falta texto em alternativa')
  assert.ok(by.quiz)
})

test('toPayload: enquete manda correct null e só os campos do contrato', () => {
  const p = toPayload({ id: 'x', type: 'poll', prompt: 'p', choices: ['a', 'b'], correct: 1, time_limit: 10, extra: 1 })
  assert.equal(p.correct, null)
  assert.equal('extra' in p, false)
})

test('princípio 1: o contador usa o relógio do servidor', () => {
  const now = Date.parse('2026-12-07T13:00:00Z')
  // aparelho 3 s atrasado em relação ao servidor
  const offset = clockOffset('2026-12-07T13:00:03Z', now)
  assert.equal(offset, 3000)
  assert.equal(secondsLeft('2026-12-07T13:00:23Z', offset, now), 20)
  assert.equal(secondsLeft('2026-12-07T12:59:00Z', offset, now), 0)
})

test('revelação, código e reconexão', () => {
  assert.deepEqual(distributionPercents([1, 3, 0, 0]), [25, 75, 0, 0])
  assert.deepEqual(distributionPercents([0, 0]), [0, 0])
  assert.equal(formatCode('482913'), '482 913')
  assert.equal(cleanCode('482-913 '), '482913')
  assert.equal(reconnectDelay(0), 1000)
  assert.equal(reconnectDelay(10), 10000)
})

test('QZ-27: leitor de SSE junta pedaços', () => {
  const feed = createSSEParser()
  assert.deepEqual(feed('event: snapshot\ndata: {"state":'), [])
  const events = feed('"lobby"}\n\nevent: ping\ndata: {}\n\n')
  assert.deepEqual(events, [{ event: 'snapshot', data: { state: 'lobby' } }, { event: 'ping', data: {} }])
})

test('decisão de 07/12/2026: a tela de partida oferece só Clássico e Times', async () => {
  const { SETUP_MODES, modeLabel } = await import('./quiz.js')
  assert.deepEqual(SETUP_MODES.map((m) => m.value), ['classic', 'teams'])
  assert.equal(modeLabel('survival'), 'Sobrevivência', 'partida antiga ainda tem rótulo')
})
