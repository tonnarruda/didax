import { test } from 'node:test'
import assert from 'node:assert/strict'

import { pickSchool, roleIn, roleInvitePhrase, roleLabel, safeReturnTo } from './session.js'

const ms = [
  { schoolId: 'a', role: 'TEACHER' },
  { schoolId: 'b', role: 'COORDINATOR' },
]

test('escola salva vale se ainda for um vínculo', () => {
  assert.deepEqual(pickSchool(ms, 'b'), { schoolId: 'b', needsChoice: false })
  assert.deepEqual(pickSchool(ms, 'sumiu'), { schoolId: null, needsChoice: true })
  assert.deepEqual(pickSchool(ms, null), { schoolId: null, needsChoice: true })
})

test('um vínculo entra direto; nenhum não pede escolha', () => {
  assert.deepEqual(pickSchool([ms[0]], null), { schoolId: 'a', needsChoice: false })
  assert.deepEqual(pickSchool([ms[0]], 'b'), { schoolId: 'a', needsChoice: false })
  assert.deepEqual(pickSchool([], null), { schoolId: null, needsChoice: false })
  assert.deepEqual(pickSchool(undefined, 'a'), { schoolId: null, needsChoice: false })
})

test('papel na escola', () => {
  assert.equal(roleIn(ms, 'b'), 'COORDINATOR')
  assert.equal(roleIn(ms, 'x'), null)
})

test('rota de volta só interna', () => {
  assert.equal(safeReturnTo('/planos/1?x=2'), '/planos/1?x=2')
  for (const bad of ['//evil.com', 'https://evil.com', '/\\evil.com', 'planos', null, undefined, 42]) {
    assert.equal(safeReturnTo(bad), '/', String(bad))
  }
  assert.equal(safeReturnTo('x', '/entrar'), '/entrar')
})

test('rótulos e frases cobrem os papéis da escola', () => {
  for (const r of ['SCHOOL_ADMIN', 'COORDINATOR', 'TEACHER']) {
    assert.ok(roleLabel[r], r)
    assert.ok(roleInvitePhrase[r], r)
  }
})
