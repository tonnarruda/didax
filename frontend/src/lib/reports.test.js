import test from 'node:test'
import assert from 'node:assert/strict'

import { REPORTS, filtersFor, isReport, refTarget } from './reports.js'

test('são os seis relatórios do PRD §6.3', () => {
  assert.deepEqual(REPORTS.map((r) => r.id), ['turma', 'disciplina', 'aluno', 'avaliacao', 'professor', 'evolucao'])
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
