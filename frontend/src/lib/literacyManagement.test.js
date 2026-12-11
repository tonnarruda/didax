import assert from 'node:assert/strict'
import { test } from 'node:test'

import { daysAgo, enemChart, filterByGrade, gradeCode, fluencyChart, gradeOptions, levelShares, monthLabel, onTrackPct, overviewSummary, writingChart } from './literacyManagement.js'

const data = {
  classes: [
    { class_id: 'c5', name: '5º A', grade: '5º ano' },
    { class_id: 'c3', name: '3ª série', grade: '3ª série do Ensino Médio' },
  ],
  flagged: [{ class_id: 'c5', name: 'Bruno' }, { class_id: 'c3', name: 'Igor' }],
  stalled: [{ title: 'Simulado 4', class_names: ['3ª série'] }],
  interventions: [{ class_name: '5º A' }],
  idle_classes: [{ class_id: 'c3' }],
  difficulties: [{ grade: 'EF5' }, { grade: 'EM3' }],
}

test('filterByGrade recorta todas as partes do painel pela série', () => {
  const f = filterByGrade(data, '5º ano')
  assert.deepEqual(f.classes.map((c) => c.class_id), ['c5'])
  assert.deepEqual(f.flagged.map((x) => x.name), ['Bruno'])
  assert.equal(f.stalled.length, 0)
  assert.equal(f.interventions.length, 1)
  assert.equal(f.idle_classes.length, 0)
  assert.deepEqual(f.difficulties.map((d) => d.grade), ['EF5'])
  assert.equal(filterByGrade(data, ''), data)
})

test('gradeCode entende os rótulos das turmas', () => {
  assert.equal(gradeCode('5º ano'), 'EF5')
  assert.equal(gradeCode('3ª série do Ensino Médio'), 'EM3')
  assert.equal(gradeCode('1º ano EM'), 'EM1')
  assert.equal(gradeCode('Infantil'), '')
})

test('gradeOptions e daysAgo', () => {
  assert.deepEqual(gradeOptions(data.classes), ['5º ano', '3ª série do Ensino Médio'])
  assert.equal(daysAgo(1), 'há 1 dia')
  assert.equal(daysAgo(9), 'há 9 dias')
})

test('levelShares e onTrackPct seguem a ordem da escala', () => {
  const s = levelShares({ adequado: 3, inicial: 1, em_desenvolvimento: 2 })
  assert.equal(s.total, 6)
  assert.deepEqual(s.segments.map((x) => [x.key, x.count]), [['inicial', 1], ['em_desenvolvimento', 2], ['adequado', 3], ['avancado', 0]])
  assert.equal(s.segments[2].pct, 50)
  assert.equal(onTrackPct({ adequado: 3, avancado: 1, inicial: 2 }), 67)
  assert.equal(onTrackPct({}), 0)
  assert.equal(levelShares(undefined).total, 0)
})

test('writingChart separa turma com barra, com poucos dados e sem avaliação', () => {
  const g = writingChart([
    { class_id: 'a', levels: { adequado: 5, inicial: 1 } },
    { class_id: 'b', levels: { inicial: 1 } },
    { class_id: 'c', levels: {} },
    { class_id: 'd' },
  ])
  assert.deepEqual(g.rows.map((r) => [r.class_id, r.total, r.onTrack]), [['a', 6, 83]])
  assert.deepEqual(g.few.map((r) => [r.class_id, r.total]), [['b', 1]])
  assert.deepEqual(g.none.map((r) => r.class_id), ['c', 'd'])
})

test('enemChart mostra só séries com aluno corrigido, na ordem C1 a C5', () => {
  const e = enemChart([
    { grade: 'EM3', enem_students: 6, enem_weakest: 'c3', enem_averages: { c1: 152, c2: 144, c3: 120, c4: 144, c5: 136 } },
    { grade: 'EF5', enem_students: 1, enem_weakest: 'c3', enem_averages: { c1: 160, c3: 120 } },
    { grade: 'EF6', enem_students: 0, enem_averages: {} },
  ])
  assert.deepEqual(e.map((x) => [x.grade, x.few]), [['EM3', false], ['EF5', true]])
  assert.deepEqual(e[0].bars.map((b) => b.key), ['c1', 'c2', 'c3', 'c4', 'c5'])
  assert.equal(e[1].bars[1].value, 0)
})

test('overviewSummary soma as turmas e pondera o ENEM por aluno', () => {
  const s = overviewSummary([
    { students: 30, participating: 6, levels: { adequado: 3, inicial: 3 }, enem_students: 1, enem_avg: 800 },
    { students: 10, participating: 4, levels: { avancado: 4 }, enem_students: 3, enem_avg: 600 },
    { students: 20, participating: 0 },
  ])
  assert.deepEqual(s, { students: 60, evaluated: 10, coverage: 17, writing: 10, onTrack: 70, enemStudents: 4, enemAvg: 650 })
  assert.deepEqual(overviewSummary([]), { students: 0, evaluated: 0, coverage: 0, writing: 0, onTrack: null, enemStudents: 0, enemAvg: null })
})

test('fluencyChart: 1º ao 5º ano com primeira e última leitura; depois do 5º, só a contagem', () => {
  const g = fluencyChart([
    { class_id: 'a', name: '1º A', stage: 'ef_iniciais', readers: 5, reading: [{ month: '2026-03', avg_wcpm: 12 }, { month: '2026-11', avg_wcpm: 38.4 }] },
    { class_id: 'b', name: '5º A', stage: 'ef_iniciais', readers: 2, reading: [{ month: '2026-03', avg_wcpm: 90 }] },
    { class_id: 'c', name: '5º C', stage: 'ef_iniciais', readers: 0, reading: [] },
    { class_id: 'd', name: '9º A', stage: 'ef_finais', readers: 2, reading: [{ month: '2026-08', avg_wcpm: 95 }] },
    { class_id: 'e', name: '1ª EM', stage: 'em', readers: 0, reading: [] },
  ])
  assert.deepEqual(g.rows.map((r) => [r.class_id, r.delta, r.single]), [['a', 26, false]])
  assert.deepEqual(g.few.map((r) => [r.class_id, r.total]), [['b', 2]])
  assert.deepEqual(g.none.map((r) => r.class_id), ['c'])
  assert.deepEqual(g.onDemand, [{ name: '9º A', readers: 2 }])
  assert.equal(g.scale, 40)
  assert.equal(monthLabel('2026-11'), 'nov')
})
