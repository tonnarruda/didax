import assert from 'node:assert/strict'
import { test } from 'node:test'

import { REFRESH_EVERY_MS, msUntilExpiry, shouldRefresh } from './session.js'

const now = Date.parse('2026-12-10T12:00:00Z')
const at = (ms) => new Date(now + ms).toISOString()

test('renova só com sessão válida e token de 5 min ou mais', () => {
  const fresh = { token: 't', issuedAt: now - 60_000, expiresAt: at(29 * 60_000) }
  const old = { token: 't', issuedAt: now - REFRESH_EVERY_MS, expiresAt: at(25 * 60_000) }
  assert.equal(shouldRefresh(fresh, now), false)
  assert.equal(shouldRefresh(old, now), true)
})

test('não renova token vencido nem sem sessão', () => {
  assert.equal(shouldRefresh(null, now), false)
  assert.equal(shouldRefresh({ token: 't', issuedAt: 0, expiresAt: at(-1) }, now), false)
  assert.equal(shouldRefresh({ token: 't', issuedAt: 0, expiresAt: 'lixo' }, now), false)
})

test('sessão gravada antes da renovação (sem issuedAt) renova na primeira atividade', () => {
  assert.equal(shouldRefresh({ token: 't', expiresAt: at(10 * 60_000) }, now), true)
})

test('tempo até vencer', () => {
  assert.equal(msUntilExpiry({ expiresAt: at(90_000) }, now), 90_000)
  assert.equal(msUntilExpiry({ expiresAt: at(-5) }, now), 0)
  assert.equal(msUntilExpiry(null, now), 0)
})
