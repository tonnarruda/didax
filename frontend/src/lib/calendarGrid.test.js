import assert from 'node:assert/strict'
import { test } from 'node:test'

import { agendaDays, followEnd, isAllDay, layoutDay, monthGrid, rangeFor, shift, titleFor, weekDays, weekRangeLabel } from './calendarGrid.js'

const iso = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
const at = (y, m, d, h = 0, min = 0) => new Date(y, m - 1, d, h, min).toISOString()

test('weekDays vai de domingo a sábado', () => {
  const days = weekDays(new Date(2026, 10, 26)) // quinta
  assert.deepEqual(days.map(iso), ['2026-11-22', '2026-11-23', '2026-11-24', '2026-11-25', '2026-11-26', '2026-11-27', '2026-11-28'])
})

test('monthGrid cobre o mês em 6 semanas a partir do domingo', () => {
  const days = monthGrid(new Date(2026, 10, 15))
  assert.equal(days.length, 42)
  assert.equal(iso(days[0]), '2026-11-01') // 1º de novembro de 2026 é domingo
  assert.equal(iso(days[41]), '2026-12-12')
})

test('rangeFor da semana é [domingo, domingo seguinte)', () => {
  const r = rangeFor('week', new Date(2026, 10, 26))
  assert.equal(iso(r.from), '2026-11-22')
  assert.equal(iso(r.to), '2026-11-29')
})

test('shift navega semanas e meses', () => {
  assert.equal(iso(shift('week', new Date(2026, 10, 26), 1)), '2026-12-03')
  assert.equal(iso(shift('month', new Date(2026, 10, 26), 1)), '2026-12-01')
  assert.equal(iso(shift('month', new Date(2026, 0, 31), -1)), '2025-12-01')
})

test('titleFor mostra o mês e a virada de mês na semana', () => {
  assert.equal(titleFor('month', new Date(2026, 10, 26)), 'Novembro de 2026')
  assert.equal(titleFor('week', new Date(2026, 10, 26)), 'Novembro de 2026')
  assert.match(titleFor('week', new Date(2026, 10, 30)), /^Nov\.? – dez\.? de 2026$/)
})

test('layoutDay posiciona pelo horário e separa sobrepostos em colunas', () => {
  const day = new Date(2026, 10, 30)
  const events = [
    { id: 'a', starts_at: at(2026, 11, 30, 13, 0), ends_at: at(2026, 11, 30, 13, 50) },
    { id: 'b', starts_at: at(2026, 11, 30, 13, 30), ends_at: at(2026, 11, 30, 14, 30) },
    { id: 'c', starts_at: at(2026, 11, 30, 15, 0), ends_at: at(2026, 11, 30, 16, 0) },
    { id: 'outro dia', starts_at: at(2026, 12, 1, 13, 0), ends_at: at(2026, 12, 1, 14, 0) },
  ]
  const blocks = layoutDay(events, day, { startHour: 7, endHour: 23 })
  const byId = Object.fromEntries(blocks.map((b) => [b.ev.id, b]))
  assert.equal(blocks.length, 3)
  assert.equal(byId.a.start, 6 * 60) // 13h − 7h
  assert.equal(byId.a.height, 50)
  assert.deepEqual([byId.a.lane, byId.b.lane, byId.a.lanes], [0, 1, 2])
  assert.deepEqual([byId.c.lane, byId.c.lanes], [0, 1]) // não sobrepõe: coluna inteira
})

test('isAllDay separa eventos de 24h ou mais', () => {
  assert.equal(isAllDay({ starts_at: at(2026, 11, 20), ends_at: at(2026, 11, 21) }), true)
  assert.equal(isAllDay({ starts_at: at(2026, 11, 20, 9), ends_at: at(2026, 11, 20, 10) }), false)
})

test('lista usa o mesmo intervalo e passo da semana', () => {
  const anchor = new Date(2026, 11, 9)
  assert.deepEqual(rangeFor('list', anchor), rangeFor('week', anchor))
  assert.equal(iso(shift('list', anchor, 1)), '2026-12-16')
})

test('weekRangeLabel dá a semana exata, cruzando mês e ano', () => {
  assert.equal(weekRangeLabel(new Date(2026, 11, 9)), '6 – 12 de dez. de 2026')
  assert.equal(weekRangeLabel(new Date(2026, 11, 1)), '29 de nov. – 5 de dez. de 2026')
  assert.equal(weekRangeLabel(new Date(2026, 11, 31)), '27 de dez. de 2026 – 2 de jan. de 2027')
})

test('agendaDays traz só os dias com evento, em ordem', () => {
  const events = [
    { id: 'b', starts_at: at(2026, 12, 10, 14), ends_at: at(2026, 12, 10, 15) },
    { id: 'a', starts_at: at(2026, 12, 10, 8), ends_at: at(2026, 12, 10, 9) },
    { id: 'c', starts_at: at(2026, 12, 7, 8), ends_at: at(2026, 12, 7, 9) },
  ]
  const days = agendaDays(events, new Date(2026, 11, 9))
  assert.deepEqual(days.map((d) => iso(d.day)), ['2026-12-07', '2026-12-10'])
  assert.deepEqual(days[1].events.map((e) => e.id), ['a', 'b'])
})

test('followEnd mantém a duração quando o início muda', () => {
  assert.equal(followEnd('2026-12-09T08:00', '2026-12-09T09:30', '2026-12-09T14:00'), '2026-12-09T15:30')
  assert.equal(followEnd('', '', '2026-12-09T14:00'), '2026-12-09T15:00')
  assert.equal(followEnd('2026-12-09T08:00', '2026-12-09T09:00', ''), '2026-12-09T09:00')
})
