import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  itemMax,
  legacyOpenTotal,
  openPointsFromScores,
  openPointsPayload,
  parsePoints,
  pointsLabel,
  previewScore,
  sourceLabel,
} from './itemScores.js'

// Prova de Português de prod: 3 V/F + 2 discursivas, 1 ponto cada.
const items = [
  { type: 'true_false', points: 1 },
  { type: 'true_false', points: 1 },
  { type: 'true_false', points: 1 },
  { type: 'open', points: 1 },
  { type: 'open', points: 1 },
]
const objectiveScores = [
  { item_index: 0, points: 1, max: 1, source: 'answer_key' },
  { item_index: 1, points: 1, max: 1, source: 'answer_key' },
  { item_index: 2, points: 1, max: 1, source: 'answer_key' },
  { item_index: 3, points: null, max: 1, source: '' },
  { item_index: 4, points: null, max: 1, source: '' },
]

test('itemMax: peso <= 0 conta como 1', () => {
  assert.equal(itemMax({ points: 2.5 }), 2.5)
  assert.equal(itemMax({ points: 0 }), 1)
  assert.equal(itemMax({}), 1)
})

test('parsePoints aceita vírgula e recusa vazio', () => {
  assert.equal(parsePoints('0,5'), 0.5)
  assert.equal(parsePoints(' 1 '), 1)
  assert.equal(parsePoints(''), null)
  assert.equal(parsePoints('abc'), null)
  assert.equal(parsePoints(undefined), null)
})

test('previewScore soma objetivas do gabarito e discursivas dos campos', () => {
  const got = previewScore(items, objectiveScores, { 3: '0,5', 4: '0.2' })
  assert.deepEqual(got, { earned: 3.7, total: 5, score: 7.4, missing: [] })
})

test('previewScore lista discursiva vazia ou fora do valor e não dá nota', () => {
  const got = previewScore(items, objectiveScores, { 3: '', 4: '1.5' })
  assert.deepEqual(got.missing, [3, 4])
  assert.equal(got.score, null)
})

test('openPointsFromScores e openPointsPayload só tratam discursivas', () => {
  const scores = [...objectiveScores.slice(0, 3), { item_index: 3, points: 0.5 }, { item_index: 4, points: 0 }]
  assert.deepEqual(openPointsFromScores(items, scores), { 3: '0.5', 4: '0' })
  assert.deepEqual(openPointsPayload(items, { 3: '0,5', 4: '0' }), [
    { item_index: 3, points: 0.5 },
    { item_index: 4, points: 0 },
  ])
})

test('legacyOpenTotal: correção antiga 7,4 = 3 objetivas + 0,7 nas discursivas', () => {
  assert.deepEqual(legacyOpenTotal(7.4, items, objectiveScores), { earned: 0.7, max: 2 })
})

test('legacyOpenTotal é null quando toda questão tem nota', () => {
  const full = objectiveScores.map((s) => ({ ...s, points: s.points ?? 0.5 }))
  assert.equal(legacyOpenTotal(8, items, full), null)
})

test('pointsLabel em pt-BR sem zeros à direita', () => {
  assert.equal(pointsLabel(0.5), '0,5')
  assert.equal(pointsLabel(1), '1')
  assert.equal(pointsLabel(0.25), '0,25')
})

test('sourceLabel: aluno só vê "gabarito"; IA concluída não parece sugestão; em branco não é IA', () => {
  const ai = { source: 'ai' }
  assert.equal(sourceLabel({ source: 'answer_key' }, { isStudent: true }), 'gabarito')
  assert.equal(sourceLabel(ai, { isStudent: true, graded: true }), '')
  assert.equal(sourceLabel({ source: 'teacher' }, { isStudent: true, graded: true }), '')
  assert.equal(sourceLabel(ai, { graded: false }), 'sugerido pela IA')
  assert.equal(sourceLabel(ai, { graded: true }), 'IA, revisado pelo professor')
  assert.equal(sourceLabel(ai, { answered: false }), 'em branco')
  assert.equal(sourceLabel({ source: 'teacher' }), 'professor')
  assert.equal(sourceLabel({}), '')
})

test('sourceLabel: nota pintada na folha não é "em branco" nem IA', () => {
  assert.equal(sourceLabel({ source: 'sheet' }, { answered: false }), 'lida da folha, a confirmar')
  assert.equal(sourceLabel({ source: 'sheet' }, { graded: true, answered: false }), 'folha do professor')
  assert.equal(sourceLabel({ source: 'sheet' }, { isStudent: true, graded: true }), '')
})

test('sourceLabel: pendente e cache da correção por questão', () => {
  assert.equal(sourceLabel({ source: 'pending' }), 'a corrigir')
  assert.equal(sourceLabel({ source: 'ai', cache: 'ai' }), 'mesma resposta corrigida antes (IA)')
  assert.equal(sourceLabel({ source: 'teacher', cache: 'self' }), 'mesma resposta corrigida antes por você')
  assert.equal(sourceLabel({ source: 'teacher', cache: 'self' }, { graded: true }), 'professor')
  assert.equal(sourceLabel({ source: 'ai', cache: 'ai' }, { isStudent: true, graded: true }), '')
})
