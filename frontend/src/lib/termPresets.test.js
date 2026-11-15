import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { periodsProblem, presetPeriods } from './termPresets.js'

describe('presetPeriods', () => {
  it('bimestres e trimestres válidos e contínuos', () => {
    assert.equal(presetPeriods('bimestre', 2026).length, 4)
    assert.equal(presetPeriods('trimestre', 2026).length, 3)
    assert.equal(periodsProblem(presetPeriods('bimestre', 2026)), '')
    assert.equal(periodsProblem(presetPeriods('trimestre', 2026)), '')
  })
})

describe('periodsProblem', () => {
  it('aponta sobreposição, ordem e campos vazios', () => {
    const p = presetPeriods('bimestre', 2026)
    p[1].start = '2026-04-10'
    assert.match(periodsProblem(p), /se sobrepõem/)
    assert.match(periodsProblem([{ name: 'X', start: '2026-05-01', end: '2026-04-01' }]), /termina antes/)
    assert.match(periodsProblem([{ name: ' ', start: '2026-05-01', end: '2026-06-01' }]), /nome/)
    assert.match(periodsProblem([]), /ao menos um/)
  })
})
