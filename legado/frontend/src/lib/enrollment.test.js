import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { endReasonLabel, enrollSummary, enrollmentLine, pickState, teacherStatus, transferTargets } from './enrollment.js'

describe('enrollSummary', () => {
  it('todos matriculados: sucesso', () => {
    const r = enrollSummary([{ outcome: 'enrolled', name: 'A' }, { outcome: 'enrolled', name: 'B' }])
    assert.equal(r.tone, 'success')
    assert.equal(r.text, '2 alunos matriculados.')
  })
  it('parte recusada: informativo, com o nome e a turma atual de quem já tem matrícula', () => {
    const r = enrollSummary([
      { outcome: 'enrolled', name: 'A' },
      { outcome: 'already_enrolled', name: 'Bia', enrollment: { class_name: '6º B' } },
      { outcome: 'inactive', name: 'Caio' },
    ])
    assert.equal(r.tone, 'info')
    assert.match(r.text, /^1 aluno matriculado\./)
    assert.match(r.text, /Bia \(6º B\)/)
    assert.match(r.text, /reative no cadastro antes: Caio/)
  })
  it('nenhum entrou: erro', () => {
    assert.equal(enrollSummary([{ outcome: 'not_found' }]).tone, 'error')
  })
})

describe('pickState', () => {
  it('distingue livre, nesta turma, em outra e inativo', () => {
    assert.equal(pickState({ status: 'active', enrollment: null }, 'c1').kind, 'free')
    assert.equal(pickState({ status: 'active', enrollment: { class_id: 'c1' } }, 'c1').kind, 'here')
    const other = pickState({ status: 'active', enrollment: { class_id: 'c2', class_name: '7º A' } }, 'c1')
    assert.deepEqual(other, { kind: 'elsewhere', note: 'Em 7º A' })
    assert.equal(pickState({ status: 'inactive', enrollment: null }, 'c1').kind, 'inactive')
  })
})

describe('transferTargets', () => {
  it('mesmo ano, ativas, sem a de origem, em ordem de nome', () => {
    const from = { id: 'a', school_year: 2026 }
    const got = transferTargets([
      { id: 'a', name: '6º A', school_year: 2026 },
      { id: 'c', name: '6º C', school_year: 2026 },
      { id: 'b', name: '6º B', school_year: 2026 },
      { id: 'x', name: '6º X', school_year: 2025 },
      { id: 'e', name: '6º E', school_year: 2026, status: 'ended' },
    ], from)
    assert.deepEqual(got.map((c) => c.id), ['b', 'c'])
  })
})

describe('enrollmentLine e motivos', () => {
  it('mostra turma, ano, período e motivo', () => {
    const line = enrollmentLine({ class_name: '6º A', school_year: 2026, status: 'ended', end_reason: 'transferred',
      started_at: '2026-02-03T12:00:00Z', ended_at: '2026-06-10T12:00:00Z' })
    assert.equal(line, '6º A · 2026 · 03/02/2026 a 10/06/2026 · Transferido')
    assert.match(enrollmentLine({ class_name: '6º B', school_year: 2026, status: 'active', started_at: '2026-06-10T12:00:00Z' }), /desde 10\/06\/2026 · Ativa$/)
    assert.equal(endReasonLabel('year_closed'), 'Fim do ano letivo')
  })
})

describe('teacherStatus', () => {
  it('pendente pode receber convite novo; ativo não mostra selo', () => {
    assert.equal(teacherStatus('pending').canReissue, true)
    assert.equal(teacherStatus('active').label, null)
  })
})
