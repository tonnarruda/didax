import test from 'node:test'
import assert from 'node:assert/strict'

import { analysisCards, assessmentPoints, topicOf, defaultClassId, pastPoints, signedScore } from './classAnalysis.js'

const base = {
  min_grade: 6,
  period: { id: 'b2', name: '2º bimestre' },
  overview: { average: 7.4, students: 20, attention: 3 },
  difficult: [{ title: 'Frações', subject: 'Matemática', average: 4.2 }],
  evolution: [
    { period_id: 'b1', name: '1º bimestre', average: 6.6, attention: 5 },
    { period_id: 'b2', name: '2º bimestre', average: 7.4, attention: 3 },
    { period_id: 'b3', name: '3º bimestre', average: null, attention: 0 },
  ],
}

const byId = (cards) => Object.fromEntries(cards.map((c) => [c.id, c]))

test('signedScore: sinal e uma casa', () => {
  assert.equal(signedScore(0.8), '+0,8')
  assert.equal(signedScore(-1.25), '-1,2')
  assert.equal(signedScore(0), '0,0')
  assert.equal(signedScore(null), '—')
})

test('pastPoints: só até o período atual e com nota', () => {
  assert.deepEqual(pastPoints(base).map((p) => p.period_id), ['b1', 'b2'])
})

test('cartões comparam com o período anterior, em %', () => {
  const c = byId(analysisCards(base))
  assert.equal(c.average.value, '74%')
  assert.equal(c.average.foot, '+8% vs 1º bimestre')
  assert.deepEqual(c.average.serie, [6.6, 7.4])
  assert.equal(c.risk.label, 'Alunos em risco')
  assert.equal(c.risk.value, '3')
  assert.equal(c.risk.foot, '-2 vs 1º bimestre')
  assert.equal(c.risk.tone, 'negative')
  assert.equal(c.errors.label, 'Assuntos com mais erro')
  assert.equal(c.errors.value, 'Frações')
  assert.equal(c.errors.foot, '58% de erro')
  assert.equal(c.evolution.value, '+8%')
  assert.equal(c.evolution.foot, '66% → 74%')
  assert.equal(c.evolution.tone, 'positive')
})

test('turma sem histórico: sem comparação nem sparkline', () => {
  const data = { ...base, difficult: [], evolution: [base.evolution[1]] }
  const c = byId(analysisCards(data))
  assert.equal(c.average.serie, null)
  assert.equal(c.average.foot, '20 aluno(s) com nota')
  assert.equal(c.risk.foot, 'média abaixo de 60%')
  assert.equal(c.errors.value, '—')
  assert.equal(c.evolution.value, '—')
  assert.equal(c.evolution.foot, 'precisa de duas avaliações com nota')
})

test('queda da média pinta a evolução de vermelho', () => {
  const data = { ...base, overview: { ...base.overview, average: 5.9 } }
  const c = byId(analysisCards(data))
  assert.equal(c.evolution.value, '-7%')
  assert.equal(c.evolution.tone, 'negative')
  assert.equal(c.average.tone, 'negative')
})

test('defaultClassId: abre na turma com mais alunos com nota', () => {
  const data = {
    options: { classes: [{ id: 'a', label: '1º A' }, { id: 'b', label: '9º A' }, { id: 'c', label: '9º B' }] },
    by_class: [{ key: 'a', students: 0 }, { key: 'b', students: 30, attention: 4 }, { key: 'c', students: 12 }],
  }
  assert.equal(defaultClassId(data), 'b')
  assert.equal(defaultClassId({ ...data, by_class: [] }), 'a')
  assert.equal(defaultClassId({ options: { classes: [] } }), '')
})

test('um período só: a série e a evolução vêm das avaliações, em ordem', () => {
  const data = {
    ...base, evolution: [base.evolution[1]],
    by_assessment: [
      { title: 'B', average: 8, created_at: '2026-11-20T10:00:00Z' },
      { title: 'A', average: 6, created_at: '2026-10-01T10:00:00Z' },
      { title: 'C', average: null, created_at: '2026-12-01T10:00:00Z' },
    ],
  }
  assert.deepEqual(assessmentPoints(data).map((a) => a.title), ['A', 'B'])
  const c = byId(analysisCards(data))
  assert.deepEqual(c.average.serie, [6, 8])
  assert.equal(c.evolution.value, '+20%')
  assert.equal(c.evolution.foot, 'da 1ª à última avaliação (2)')
})

test('topicOf: tira o tipo da frente do título', () => {
  assert.equal(topicOf('Prova – Funções afins'), 'Funções afins')
  assert.equal(topicOf('Simulado: ENEM'), 'ENEM')
  assert.equal(topicOf('Frações'), 'Frações')
  assert.equal(topicOf(undefined), '')
})

test('só o card de risco fica vermelho', () => {
  const c = byId(analysisCards(base))
  assert.equal(c.risk.alert, true)
  assert.ok(!c.errors.alert && !c.average.alert && !c.evolution.alert)
})
