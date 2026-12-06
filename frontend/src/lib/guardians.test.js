import assert from 'node:assert/strict'
import { test } from 'node:test'

import { parseInviteToken } from './invite.js'
import { accessLabel, activityStatus, inviteURL, kindLabel, linkErrors, linksSummary, NEVER_SHOWN, visibleSections } from './guardians.js'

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
