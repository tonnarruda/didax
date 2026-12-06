import assert from 'node:assert/strict'
import { test } from 'node:test'

import { parseInviteToken } from './invite.js'
import { accessLabel, activityStatus, defaultGradePeriod, gradesIn, inviteURL, kindLabel, linkErrors, linksSummary, NEVER_SHOWN, visibleSections } from './guardians.js'

test('rótulos', () => {
  assert.equal(accessLabel('pending'), 'Convite pendente')
  assert.equal(accessLabel('xpto'), '—')
  assert.equal(activityStatus('pendente').label, 'Não entregue')
  assert.equal(activityStatus('corrigida').tone, 'ok')
  assert.equal(kindLabel('simulado'), 'Simulado')
  assert.match(NEVER_SHOWN, /Observações pedagógicas.*diagnóstico.*intervenções.*devolutivas/)
})

test('seções na ordem da tela, só as liberadas', () => {
  assert.deepEqual(visibleSections(['grades', 'report_card']).map((s) => s.key), ['report_card', 'grades'])
  assert.deepEqual(visibleSections([]), [])
  assert.deepEqual(visibleSections(), [])
})

test('convite e resumo', () => {
  assert.equal(inviteURL('http://x', 'a b'), 'http://x/convite#token=a%20b')
  // A tela do convite lê o token do fragmento: o link tem que abrir nela.
  assert.equal(parseInviteToken(new URL(inviteURL('http://x', 'OzG_-9v')).hash), 'OzG_-9v')
  assert.equal(linksSummary([{ status: 'active' }, { status: 'revoked' }, { status: 'active' }]), '2 ativos · 1 revogado')
  assert.equal(linksSummary([{ status: 'active' }]), '1 ativo')
  assert.equal(linksSummary([]), '0 ativos')
})

test('formulário de vínculo', () => {
  assert.deepEqual(Object.keys(linkErrors({})).sort(), ['class_id', 'guardian_email', 'relationship', 'student_id'])
  assert.equal(linkErrors({ class_id: 'c', student_id: 's', guardian_email: 'sem-arroba', relationship: 'mae' }).guardian_email, 'E-mail inválido.')
  assert.deepEqual(linkErrors({ class_id: 'c', student_id: 's', guardian_email: ' mae@x.com.br ', relationship: 'mae' }), {})
})

test('aba de notas que abre primeiro', () => {
  const p = (id, count) => ({ id, name: id, count })
  // Bimestre de hoje com nota: abre nele.
  assert.equal(defaultGradePeriod({ current: '2026-3', periods: [p('2026-1', 2), p('2026-2', 1), p('2026-3', 1), p('2026-4', 0)] }), '2026-3')
  // Bimestre de hoje ainda sem nota: abre no anterior mais recente com nota, não no 1º.
  assert.equal(defaultGradePeriod({ current: '2026-3', periods: [p('2026-1', 2), p('2026-2', 1), p('2026-3', 0), p('2026-4', 0)] }), '2026-2')
  // Pula o anterior vazio, mas nunca abre no futuro.
  assert.equal(defaultGradePeriod({ current: '2026-3', periods: [p('2026-1', 2), p('2026-2', 0), p('2026-3', 0), p('2026-4', 3)] }), '2026-1')
  // Nenhuma nota: o de hoje.
  assert.equal(defaultGradePeriod({ current: '2026-2', periods: [p('2026-1', 0), p('2026-2', 0)] }), '2026-2')
  // Ano anterior com nota e o atual vazio: abre no do ano anterior.
  assert.equal(defaultGradePeriod({ current: '2026-1', periods: [p('2025-4', 1), p('2026-1', 0), p('2026-2', 0)] }), '2025-4')
  assert.equal(defaultGradePeriod({ periods: [] }), '')
  assert.equal(defaultGradePeriod(undefined), '')
})

test('notas de um período', () => {
  const view = { items: [{ assessment_id: 'a', period_id: '2026-2' }, { assessment_id: 'b', period_id: '2026-1' }, { assessment_id: 'c', period_id: '2026-2' }] }
  assert.deepEqual(gradesIn(view, '2026-2').map((g) => g.assessment_id), ['a', 'c'])
  assert.deepEqual(gradesIn(view, '2026-4'), [])
  assert.deepEqual(gradesIn(undefined, '2026-1'), [])
})
