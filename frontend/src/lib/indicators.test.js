import test from 'node:test'
import assert from 'node:assert/strict'

import { distributionBars, evolutionColumns, kpis, percent, rankGroups, score, sections } from './indicators.js'

const data = {
  min_grade: 6,
  period: { id: '2026-4', name: '4º bimestre' },
  overview: {
    average: 5.8, students: 4, attention: 2, assessments: 4, exams: 3, activities: 1,
    graded: 6, pending: 1, correction_rate: 85.7, classes: 3, enrolled: 4, teachers: 3, inactive_classes: 1,
  },
  distribution: [
    { label: '0–2,9', min: 0, max: 2.9, count: 0 }, { label: '3–4,9', min: 3, max: 4.9, count: 1 },
    { label: '5–5,9', min: 5, max: 5.9, count: 1 }, { label: '6–7,9', min: 6, max: 7.9, count: 2 },
    { label: '8–10', min: 8, max: 10, count: 0 },
  ],
  evolution: [
    { period_id: '2026-1', name: '1º bimestre', average: null },
    { period_id: '2026-3', name: '3º bimestre', average: 7.8 },
    { period_id: '2026-4', name: '4º bimestre', average: 5.8 },
  ],
}

test('score e percent formatam em pt-BR e mostram traço sem valor', () => {
  assert.equal(score(5.75), '5,8')
  assert.equal(score(6), '6,0')
  assert.equal(score(null), '—')
  assert.equal(percent(85.7), '86%')
  assert.equal(percent(null), '—')
})

test('professor vê alunos, avaliações, atividades, corrigidas, média e atenção (F1-09)', () => {
  const k = kpis('teacher', data)
  assert.deepEqual(k.map((c) => c.id), ['students', 'exams', 'activities', 'graded', 'average', 'attention'])
  assert.equal(k.find((c) => c.id === 'exams').value, '3')
  assert.equal(k.find((c) => c.id === 'graded').sub, '1 pendente(s) · 86%')
  assert.equal(k.find((c) => c.id === 'attention').sub, 'de 4 alunos com nota · média abaixo de 6,0')
  assert.equal(k.find((c) => c.id === 'attention').tone, 'warn')
})

test('coordenação e direção veem contagens reais de turmas, professores e alunos', () => {
  const c = kpis('coordinator', data)
  assert.deepEqual(c.map((x) => [x.id, x.value]), [['classes', '3'], ['teachers', '3'], ['students', '4'], ['average', '5,8'], ['attention', '2']])
  assert.equal(c[0].sub, '1 encerrada(s) ou arquivada(s)')
  const d = kpis('director', data)
  assert.equal(d.at(-1).value, '86%')
  assert.deepEqual(sections('director'), ['evolution', 'grades', 'subjects', 'classes', 'difficult'])
})

test('o corte vem do ano letivo, não fixo em 6', () => {
  const k = kpis('teacher', { ...data, min_grade: 7 })
  assert.equal(k.find((c) => c.id === 'attention').sub, 'de 4 alunos com nota · média abaixo de 7,0')
})

test('turmas: mais alunos em atenção primeiro, depois a menor média; sem nota no fim', () => {
  const ranked = rankGroups([
    { label: '7º C', average: null, attention: 0 },
    { label: '7º A', average: 6, attention: 1 },
    { label: '7º B', average: 5, attention: 1 },
    { label: '8º A', average: 8, attention: 0 },
  ])
  assert.deepEqual(ranked.map((g) => g.label), ['7º B', '7º A', '8º A', '7º C'])
})

test('distribuição em % e faixas abaixo do corte marcadas', () => {
  const bars = distributionBars(data)
  assert.deepEqual(bars.map((b) => b.pct), [0, 25, 25, 50, 0])
  assert.deepEqual(bars.map((b) => b.below), [true, true, true, false, false])
})

test('evolução: período sem nota fica sem barra, não com zero', () => {
  const cols = evolutionColumns(data)
  assert.equal(cols[0].label, '—')
  assert.equal(cols[0].height, 0)
  assert.equal(cols[1].height, 78)
  assert.equal(cols[2].below, true)
  assert.equal(cols[2].current, true)
})

test('aba Desempenho da turma: contagens da turma, sem tabela de turmas', () => {
  assert.deepEqual(kpis('class', data).map((c) => c.id), ['students', 'exams', 'activities', 'graded', 'average', 'attention'])
  assert.equal(kpis('class', data)[0].sub, 'matriculados na turma')
  assert.deepEqual(sections('class'), ['subjects', 'attention', 'evolution', 'difficult'])
})

test('I-11: alunos sem nota aparecem no cartão de alunos', () => {
  const withMissing = { ...data, overview: { ...data.overview, without_grade: 2 } }
  const card = kpis('coordinator', withMissing).find((c) => c.id === 'students')
  assert.equal(card.sub, '2 sem nota no período')
  assert.equal(card.tone, 'warn')
  assert.equal(kpis('class', data)[0].sub, 'matriculados na turma')
})
