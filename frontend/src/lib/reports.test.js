import test from 'node:test'
import assert from 'node:assert/strict'

import { REPORTS, compareAfterPeriodChange, filtersFor, isReport, refTarget } from './reports.js'

test('são os seis relatórios do PRD §6.3 e o comparativo (F4-04)', () => {
  assert.deepEqual(REPORTS.map((r) => r.id), ['turma', 'disciplina', 'aluno', 'avaliacao', 'professor', 'evolucao', 'comparativo'])
  assert.equal(isReport('aluno'), true)
  assert.equal(isReport('bncc'), false)
})

test('cada linha leva ao registro de origem', () => {
  assert.deepEqual(refTarget({ type: 'class', id: 'cls_1' }), { path: '/turmas/cls_1' })
  assert.deepEqual(refTarget({ type: 'assessment', id: 'asm_1' }), { path: '/avaliacoes/asm_1' })
  assert.deepEqual(refTarget({ type: 'student', id: 'stu_1' }), { report: 'avaliacao', studentId: 'stu_1' })
  assert.equal(refTarget(null), null)
})

test('a evolução não manda o período: mostra o ano inteiro', () => {
  const f = { period: '2026-2', classId: 'c', subject: '', teacherId: '', studentId: '' }
  assert.equal(filtersFor('turma', f).period, '2026-2')
  assert.equal('period' in filtersFor('evolucao', f), false)
})

test('comparativo (F4-04): só ele leva o segundo período', () => {
  const f = { period: '2026-2', compare: '2026-1', classId: '', subject: '', teacherId: '', studentId: '' }
  assert.equal(filtersFor('comparativo', f).compare, '2026-1')
  assert.equal(filtersFor('turma', f).compare, undefined)
  assert.equal('period' in filtersFor('evolucao', f), false)
})

test('comparativo: trocar o período A de tipo devolve o B ao padrão', () => {
  assert.equal(compareAfterPeriodChange('2026-3', '2026-1'), '2026-1')
  assert.equal(compareAfterPeriodChange('2026', '2026-1'), '')
  assert.equal(compareAfterPeriodChange('2026-1', '2026-1'), '')
  assert.equal(compareAfterPeriodChange('2026', '2025'), '2025')
})
