import assert from 'node:assert/strict'
import { test } from 'node:test'

import { lessonDates, scheduleLabel } from './schedule.js'

test('lessonDates segue os dias da turma a partir da data inicial', () => {
  // 2026-06-01 é segunda-feira.
  assert.deepEqual(lessonDates({ weekdays: [1, 3], from: '2026-06-01', count: 4 }), [
    '2026-06-01', '2026-06-03', '2026-06-08', '2026-06-10',
  ])
})

test('lessonDates começa no próximo dia de aula quando o início não é um', () => {
  assert.deepEqual(lessonDates({ weekdays: [5], from: '2026-06-01', count: 2 }), ['2026-06-05', '2026-06-12'])
})

test('lessonDates para no fim do período, mesmo sem completar a contagem', () => {
  assert.deepEqual(lessonDates({ weekdays: [1], from: '2026-06-01', count: 5, until: '2026-06-15' }), [
    '2026-06-01', '2026-06-08', '2026-06-15',
  ])
})

test('lessonDates sem grade, sem início ou sem contagem devolve vazio', () => {
  assert.deepEqual(lessonDates({ weekdays: [], from: '2026-06-01', count: 3 }), [])
  assert.deepEqual(lessonDates({ weekdays: [1], from: '', count: 3 }), [])
  assert.deepEqual(lessonDates({ weekdays: [1], from: '2026-06-01', count: 0 }), [])
})

test('scheduleLabel resume a grade da turma', () => {
  assert.equal(scheduleLabel({ weekdays: [3, 1], start_time: '13:00' }), 'Seg, Qua • 13:00')
  assert.equal(scheduleLabel({ weekdays: [] }), null)
})
