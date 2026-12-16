import assert from 'node:assert/strict'
import { test } from 'node:test'

import { dayKey, dayLabel, dayWithWeekday, linesByDay, linesOf, monthLong, shareOf, statementLines } from './statement.js'

test('mês por extenso', () => {
  assert.equal(monthLong('2026-12'), 'dezembro de 2026')
  assert.equal(monthLong('2027-03'), 'março de 2027')
  assert.equal(monthLong('lixo'), 'lixo')
})

test('dia no fuso de Brasília', () => {
  // 01:30 UTC de 04/12 ainda é 03/12 em Brasília.
  assert.equal(dayKey('2026-12-04T01:30:00Z'), '2026-12-03')
  assert.equal(dayLabel('2026-12-03'), '03/12')
})

const e = (kind, at, extra = {}) => ({ id: `${kind}-${at}`, kind, at, credits: 6, user_id: 'u1', user_name: 'Ana', feature: 'plano_gerar', ...extra })

test('usos da mesma pessoa, funcionalidade e dia viram uma linha; devolução desconta', () => {
  const lines = statementLines([
    e('grant', '2026-12-01T12:00:00Z', { credits: 500, reason: 'pacote_vendido', note: 'interno: revisar', user_id: '', user_name: '' }),
    e('debit', '2026-12-03T12:00:00Z'),
    e('debit', '2026-12-03T15:00:00Z'),
    e('refund', '2026-12-03T15:01:00Z', { credits: 2 }),
    e('debit', '2026-12-03T16:00:00Z', { user_id: 'u2', user_name: 'Bia' }),
    e('debit', '2026-12-04T12:00:00Z'),
    e('adjust', '2026-12-05T12:00:00Z', { credits: 50, note: 'Revogado', user_id: '', user_name: '' }),
  ])
  assert.deepEqual(
    lines.map((l) => [l.day, l.kind, l.who, l.uses, l.credits]),
    [
      ['2026-12-01', 'liberacao', '', 0, 500],
      ['2026-12-03', 'uso', 'Ana', 2, -10],
      ['2026-12-03', 'uso', 'Bia', 1, -6],
      ['2026-12-04', 'uso', 'Ana', 1, -6],
      ['2026-12-05', 'ajuste', '', 0, -50],
    ],
  )
  // Observação do operador não vai para a escola.
  assert.ok(!lines.some((l) => /interno|Revogado/.test(l.what)))
  assert.equal(lines[0].what, 'Pacote de créditos contratado')
})

test('uso todo devolvido some; pessoa sem nome no cadastro', () => {
  const lines = statementLines([e('debit', '2026-12-03T12:00:00Z', { user_name: '' }), e('refund', '2026-12-03T12:01:00Z')])
  assert.equal(lines.length, 0)
  const [l] = statementLines([e('debit', '2026-12-03T12:00:00Z', { user_name: '' })])
  assert.equal(l.who, 'Pessoa removida')
})

test('parte do uso', () => {
  assert.equal(shareOf(25, 100), 25)
  assert.equal(shareOf(1, 3), 33)
  assert.equal(shareOf(5, 0), 0)
  assert.equal(shareOf(-2, 10), 0)
})

test('dia com dia da semana, sem depender do fuso', () => {
  assert.equal(dayWithWeekday('2026-12-03'), 'qui., 03/12')
  assert.equal(dayWithWeekday('2026-12-06'), 'dom., 06/12')
  assert.equal(dayWithWeekday('lixo'), 'lixo')
})

const mixed = [
  { id: 'g1', at: '2026-12-01T13:00:00Z', kind: 'grant', reason: 'pacote_vendido', credits: 500 },
  { id: 'e1', at: '2026-12-01T13:00:00Z', kind: 'debit', user_id: 'u1', user_name: 'Ana', feature: 'plano_gerar', credits: 6 },
  { id: 'e2', at: '2026-12-01T15:00:00Z', kind: 'debit', user_id: 'u2', user_name: 'Bruno', feature: 'questoes', credits: 4 },
  { id: 'e3', at: '2026-12-02T15:00:00Z', kind: 'debit', user_id: 'u1', user_name: 'Ana', feature: 'questoes', credits: 4 },
  { id: 'e4', at: '2026-12-02T16:00:00Z', kind: 'debit', user_id: 'u1', user_name: 'Ana', feature: 'questoes', credits: 4 },
]

test('filtro por pessoa: só os usos dela, sem pacotes da escola', () => {
  const lines = statementLines(mixed)
  assert.equal(linesOf(lines, '').length, lines.length)
  const ana = linesOf(lines, 'u1')
  assert.deepEqual(ana.map((l) => [l.day, l.what, l.uses, l.credits]), [
    ['2026-12-01', 'Gerar plano de aula', 1, -6],
    ['2026-12-02', 'Banco de questões', 2, -8],
  ])
  assert.equal(linesOf(lines, 'ninguem').length, 0)
})

test('agrupa por dia com o total do dia', () => {
  const days = linesByDay(statementLines(mixed))
  assert.deepEqual(days.map((d) => [d.day, d.lines.length, d.uses, d.credits]), [
    ['2026-12-01', 3, 2, 490],
    ['2026-12-02', 1, 2, -8],
  ])
  // Pacote da escola primeiro; depois por pessoa (Ana antes de Bruno).
  assert.deepEqual(days[0].lines.map((l) => l.kind === 'uso' ? l.who : l.kind), ['liberacao', 'Ana', 'Bruno'])
  assert.deepEqual(linesByDay([]), [])
})
