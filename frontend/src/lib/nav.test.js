import { test } from 'node:test'
import assert from 'node:assert/strict'

import { isActive, navItems, seesFullWallet } from './nav.js'

const ids = (role) => navItems(role).map((i) => i.id)

test('menu pelo papel', () => {
  assert.deepEqual(ids('TEACHER'), ['inicio', 'planos', 'turmas'])
  assert.deepEqual(ids('COORDINATOR'), ['inicio', 'planos', 'turmas', 'equipe', 'creditos'])
  assert.deepEqual(ids('SCHOOL_ADMIN'), ['inicio', 'planos', 'turmas', 'equipe', 'creditos', 'escola'])
  assert.deepEqual(ids('PLATFORM_ADMIN'), [])
  assert.deepEqual(ids(undefined), [])
  assert.equal(navItems('TEACHER')[0].roles, undefined)
})

test('item ativo', () => {
  const [inicio, planos] = navItems('TEACHER')
  assert.ok(isActive(inicio, '/'))
  assert.ok(!isActive(inicio, '/planos'))
  assert.ok(isActive(planos, '/planos'))
  assert.ok(isActive(planos, '/planos/abc'))
  assert.ok(!isActive(planos, '/planosx'))
})

test('carteira completa só para coordenação e direção', () => {
  assert.ok(seesFullWallet('COORDINATOR'))
  assert.ok(seesFullWallet('SCHOOL_ADMIN'))
  assert.ok(!seesFullWallet('TEACHER'))
  assert.ok(!seesFullWallet('PLATFORM_ADMIN'))
  assert.ok(!seesFullWallet(undefined))
  assert.ok(!seesFullWallet(null))
})
