import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { defaultFromYear, rolloverCounts, rolloverPending, stageNote } from './rollover.js'

describe('virada do ano (F1-18)', () => {
  it('sugere o ano de origem pelo semestre', () => {
    assert.equal(defaultFromYear(new Date(2026, 11, 10)), 2026)
    assert.equal(defaultFromYear(new Date(2026, 6, 1)), 2026)
    assert.equal(defaultFromYear(new Date(2027, 0, 15)), 2026)
    assert.equal(defaultFromYear(new Date(2027, 5, 30)), 2026)
  })

  it('conta só as passadas ainda ativas para encerrar', () => {
    const items = [
      { class_id: 'a', promoted_to: 'x', status: 'active' },
      { class_id: 'b', promoted_to: 'y', status: 'ended' },
      { class_id: 'c', status: 'active' },
    ]
    assert.equal(rolloverPending(items), 1)
  })

  it('avisa as turmas que fecham etapa', () => {
    assert.match(stageNote('fundamental'), /médio/)
    assert.match(stageNote('medio'), /forma/)
    assert.equal(stageNote(''), '')
  })

  it('resume o marcado e o já feito', () => {
    const items = [{ class_id: 'a' }, { class_id: 'b' }, { class_id: 'c', promoted_to: 'z' }]
    assert.equal(rolloverCounts(items, { a: { on: true }, b: { on: false } }), '1 de 2 turmas marcadas · 1 já passada')
    assert.equal(rolloverCounts([{ class_id: 'a' }], { a: { on: true } }), '1 de 1 turma marcada')
  })
})
