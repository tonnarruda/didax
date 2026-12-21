import assert from 'node:assert/strict'
import test from 'node:test'

import { NO_PACK_MESSAGE, correctionsLabel, packStatus, packsView } from './literacyPacks.js'

const now = new Date('2026-12-21T12:00:00Z')
const pack = (over = {}) => ({
  id: 'pk_1',
  name: '1.000 correções',
  corrections: 1000,
  used: 120,
  remaining: 880,
  starts_at: '2026-06-01T12:00:00Z',
  expires_at: '2027-06-01T12:00:00Z',
  expired: false,
  ...over,
})

test('correctionsLabel: singular, plural e milhar em pt-BR', () => {
  assert.equal(correctionsLabel(1), '1 correção')
  assert.equal(correctionsLabel(1000), '1.000 correções')
  assert.equal(correctionsLabel(undefined), '0 correções')
})

test('packsView: saldo, próximo vencimento e linhas', () => {
  const v = packsView({ remaining: 880, next_expiry: '2027-06-01T12:00:00Z', next_expiry_remaining: 880, packs: [pack()] }, now)
  assert.equal(v.empty, false)
  assert.equal(v.remaining, '880 correções')
  assert.deepEqual(v.nextExpiry, { date: '01/06/2027', count: '880 correções', text: '880 correções vencem em 01/06/2027' })
  assert.deepEqual(v.rows.map((r) => [r.name, r.usage, r.validity, r.status.label]), [
    ['1.000 correções', '120 de 1.000 usadas', '01/06/2026 a 01/06/2027', 'Em uso'],
  ])
})

test('packsView: sem saldo vira vazio, sem vencimento; vencidos vão para o fim', () => {
  const v = packsView({
    remaining: 0,
    next_expiry: null,
    next_expiry_remaining: 0,
    packs: [pack({ id: 'old', expired: true, remaining: 300 }), pack({ id: 'used', used: 1000, remaining: 0, expires_at: '2027-12-01T12:00:00Z' })],
  }, now)
  assert.equal(v.empty, true)
  assert.equal(v.nextExpiry, null)
  assert.deepEqual(v.rows.map((r) => [r.id, r.status.label]), [['used', 'Esgotado'], ['old', 'Vencido']])
  assert.equal(packsView(null, now).empty, true)
  assert.deepEqual(packsView(null, now).rows, [])
  assert.match(NO_PACK_MESSAGE, /aguardam até a Didax liberar um novo pacote/)
})

test('packStatus: pacote que ainda não começou', () => {
  assert.equal(packStatus(pack({ starts_at: '2027-01-10T12:00:00Z' }), now).key, 'future')
  assert.equal(packsView({ remaining: 5, next_expiry: '2027-06-01T12:00:00Z', next_expiry_remaining: 1, packs: [] }, now).nextExpiry.text, '1 correção vence em 01/06/2027')
})
