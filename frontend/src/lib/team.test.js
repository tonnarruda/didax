import { test } from 'node:test'
import assert from 'node:assert/strict'

import { actionDone, memberActions, seatsText, sortMembers, usesSeat } from './team.js'

const m = (userId, role, status, name = userId) => ({ userId, role, status, name })

test('só a direção altera; nunca a si mesma nem outra direção (SPEC-002 FR-26)', () => {
  assert.deepEqual(memberActions(m('t', 'TEACHER', 'ACTIVE'), 'COORDINATOR', 'c'), [])
  assert.deepEqual(memberActions(m('t', 'TEACHER', 'ACTIVE'), 'TEACHER', 'x'), [])
  assert.deepEqual(memberActions(m('a', 'SCHOOL_ADMIN', 'ACTIVE'), 'SCHOOL_ADMIN', 'me'), [])
  assert.deepEqual(memberActions(m('me', 'COORDINATOR', 'ACTIVE'), 'SCHOOL_ADMIN', 'me'), [])
})

test('ações por papel e status', () => {
  assert.deepEqual(memberActions(m('t', 'TEACHER', 'ACTIVE'), 'SCHOOL_ADMIN', 'me'), ['toCoordinator', 'suspend'])
  assert.deepEqual(memberActions(m('c', 'COORDINATOR', 'ACTIVE'), 'SCHOOL_ADMIN', 'me'), ['toTeacher', 'suspend'])
  assert.deepEqual(memberActions(m('t', 'TEACHER', 'SUSPENDED'), 'SCHOOL_ADMIN', 'me'), ['reactivate'])
  assert.deepEqual(memberActions(m('t', 'TEACHER', 'INVITED'), 'SCHOOL_ADMIN', 'me'), [])
})

test('o que ocupa vaga de professor (SPEC-003 FR-52)', () => {
  assert.ok(usesSeat('toTeacher', m('c', 'COORDINATOR', 'ACTIVE')))
  assert.ok(usesSeat('reactivate', m('t', 'TEACHER', 'SUSPENDED')))
  assert.ok(!usesSeat('reactivate', m('c', 'COORDINATOR', 'SUSPENDED')))
  assert.ok(!usesSeat('suspend', m('t', 'TEACHER', 'ACTIVE')))
  assert.ok(!usesSeat('toCoordinator', m('t', 'TEACHER', 'ACTIVE')))
})

test('texto das vagas e ordem', () => {
  assert.equal(seatsText({ teacherSeats: 10, used: 3 }), '3 de 10 vagas de professor usadas')
  assert.equal(seatsText({ teacherSeats: 1, used: 1 }), '1 de 1 vaga de professor usada')
  assert.equal(seatsText(null), '')
  const out = sortMembers([m('s', 'TEACHER', 'SUSPENDED', 'Ana'), m('i', 'TEACHER', 'INVITED', 'Bia'), m('b', 'TEACHER', 'ACTIVE', 'Zé'), m('a', 'TEACHER', 'ACTIVE', 'Álvaro')])
  assert.deepEqual(out.map((x) => x.userId), ['a', 'b', 'i', 's'])
})

test('aviso por ação', () => {
  assert.equal(actionDone('suspend', 'Eva'), 'Acesso de Eva suspenso.')
  assert.equal(actionDone('reactivate', 'Eva'), 'Acesso de Eva reativado.')
  assert.equal(actionDone('toCoordinator', 'Eva'), 'Eva agora faz parte da coordenação.')
  assert.equal(actionDone('toTeacher', 'Eva'), 'Eva agora é professor.')
})
