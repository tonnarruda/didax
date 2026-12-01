import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  ANNUAL_AI_ACTIONS,
  annualMeta,
  annualCardFact,
  annualSkills,
  annualTotals,
  isSinglePeriod,
  periodKind,
  periodLessons,
  periodsLabel,
  scopeChip,
} from './annual.js'

const annual = {
  period_kind: 'bimestre',
  lessons_per_week: 3,
  periods: [
    { name: '1º bimestre', units: [{ lessons: 12, skills: [{ code: 'EF05MA03' }] }, { lessons: '8', skills: [] }] },
    { name: '2º bimestre', units: [{ lessons: 10, skills: [{ code: 'ef05ma03' }, { code: 'EF05MA02' }] }] },
  ],
}

test('periodLessons e annualTotals somam aulas e contam habilidades distintas', () => {
  assert.equal(periodLessons(annual.periods[0]), 20)
  assert.deepEqual(annualTotals(annual), { lessons: 30, units: 3, skills: 2 })
  assert.deepEqual(annualTotals(null), { lessons: 0, units: 0, skills: 0 })
})

test('annualMeta resume o ano com plural certo', () => {
  assert.equal(annualMeta(annual), '2 bimestres • 3 aulas/semana • 30 aulas previstas')
  assert.equal(annualMeta({ period_kind: 'trimestre', periods: [{ units: [] }] }), '1 trimestre')
  assert.equal(annualMeta(null), '')
})

test('annualSkills junta sem repetir código', () => {
  assert.deepEqual(annualSkills(annual).map((s) => s.code), ['EF05MA03', 'EF05MA02'])
})

test('ações de aula ficam fora do plano anual', () => {
  assert.ok(ANNUAL_AI_ACTIONS.has('simplify'))
  assert.ok(!ANNUAL_AI_ACTIONS.has('generate_homework'))
  assert.ok(!ANNUAL_AI_ACTIONS.has('insert_dynamic'))
})

test('annualCardFact cabe no card em duas linhas curtas', () => {
  assert.deepEqual(annualCardFact(annual), { label: '2 bimestres', value: '30 aulas' })
  assert.deepEqual(annualCardFact({ period_kind: 'trimestre', periods: [{ units: [{ lessons: 1 }] }] }), { label: '1 trimestre', value: '1 aula' })
  assert.deepEqual(annualCardFact(undefined), { label: 'Ano', value: '—' })
})

const single = (kind, n) => ({
  period_kind: kind,
  period_number: n,
  lessons_per_week: 2,
  periods: [{ name: `${n}º ${kind}`, units: [] }],
})

test('plano de um período só: nomeia o período', () => {
  assert.equal(isSinglePeriod(single('semestre', 2)), true)
  assert.equal(periodsLabel(single('semestre', 2)), '2º semestre')
  assert.equal(scopeChip(single('trimestre', 1)), 'Trimestre')
  assert.equal(annualCardFact(single('bimestre', 3)).label, '3º bimestre')
})

test('plano do ano: conta os períodos, inclusive semestre', () => {
  const year = { period_kind: 'semestre', periods: [{ units: [] }, { units: [] }] }
  assert.equal(isSinglePeriod(year), false)
  assert.equal(periodsLabel(year), '2 semestres')
  assert.equal(scopeChip(year), 'Anual')
  assert.equal(periodKind({ period_kind: 'quinzena' }), 'bimestre')
})
