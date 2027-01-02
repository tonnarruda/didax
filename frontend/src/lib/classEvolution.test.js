import assert from 'node:assert/strict'
import test from 'node:test'

import { chartRuns, chartScale, coverage, historyRows, historySummary, reading, shortPeriod, spread } from './classEvolution.js'

const pt = (average, students = 4, attention = 0) => ({ average, students: average === null ? 0 : students, attention })
const make = (classes, overall, future = []) => ({
  min_grade: 6,
  periods: overall.map((_, i) => ({ id: `b${i + 1}`, name: `${i + 1}º bimestre`, future: future.includes(i) })),
  overall: overall.map((v) => pt(v)),
  classes: classes.map(([name, ...v]) => ({ class_id: name, class_name: name, points: v.map((x, i) => ({ ...(Array.isArray(x) ? pt(...x) : pt(x)), name: `${i + 1}º bimestre` })) })),
})
const mock = make([['6A', null, null, null, 6.9], ['7B', null, null, null, [5.9, 4, 2]]], [null, null, null, 6.5])

test('retrato do último período com nota', () => {
  const s = historySummary(mock)
  assert.deepEqual([s.period.name, s.average, s.ok.length, s.low[0].name], ['4º bimestre', 6.5, 1, '7B'])
  assert.match(reading(mock, s).text, /^7B está com média 5,9, abaixo da mínima de 6,0: 2 de 4 alunos/)
  assert.equal(historySummary(make([['6A', null]], [null])), null)
  // Exatamente a mínima não está abaixo.
  assert.equal(historySummary(make([['6A', 6]], [6])).low.length, 0)
  assert.deepEqual(historyRows(mock, s)[2].slice(-3), [5.9, 4, 'Abaixo da mínima'])
})

test('cobertura: futuro não é falta', () => {
  assert.deepEqual(coverage(mock), { ok: false, value: '1º–3º sem registro', text: 'Apenas 4º bimestre lançado' })
  assert.equal(coverage(make([['6A', 7, 7, null, null]], [7, 7, null, null], [2, 3])).value, 'Completa')
  assert.equal(coverage(make([['6A', null, 7, null, 7]], [null, 7, null, 7])).value, '1º e 3º sem registro')
  assert.equal(coverage(make([['6A', 7], ['7B', null]], [7])).text, 'No 1º bimestre, falta nota de 7B')
})

test('sem turma abaixo, a leitura mostra a maior queda', () => {
  const d = make([['6A', 8, 7], ['7B', 7, 7]], [7.5, 7])
  assert.match(reading(d, historySummary(d)).text, /6A caiu de 8,0 no 1º bimestre para 7,0/)
})

test('gráfico: escala, buracos e rótulos sem se cobrir', () => {
  const { lo, hi, y } = chartScale(historySummary(mock).rows, 6)
  assert.deepEqual([lo, hi, y(hi), y(lo)], [4, 8, 0, 100])
  assert.equal(chartRuns([pt(5), pt(6), pt(null), pt(7)]).length, 1)
  assert.deepEqual(spread([50, 48, 100], 40, 200), [88, 48, 128])
  assert.deepEqual(spread([190, 200], 40, 200), [160, 200])
  assert.equal(shortPeriod('4º bimestre'), '4º bim.')
})
