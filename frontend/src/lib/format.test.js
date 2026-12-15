import { test } from 'node:test'
import assert from 'node:assert/strict'

import { credits, firstName, initials, relativeDate } from './format.js'

test('créditos', () => {
  assert.equal(credits(1), '1 crédito')
  assert.equal(credits(0), '0 créditos')
  assert.equal(credits(1000), '1.000 créditos')
  assert.equal(credits(undefined), '0 créditos')
})

test('data relativa', () => {
  const now = new Date('2026-12-15T15:00:00Z')
  const ago = (s) => new Date(now - s * 1000).toISOString()
  assert.equal(relativeDate(ago(10), now), 'agora')
  assert.equal(relativeDate(ago(5 * 60), now), 'há 5 min')
  assert.equal(relativeDate(ago(3 * 3600), now), 'há 3 h')
  assert.equal(relativeDate(ago(30 * 3600), now), 'ontem')
  assert.equal(relativeDate(ago(4 * 86400), now), 'há 4 dias')
  assert.equal(relativeDate('2026-12-01T12:00:00Z', now), '01/12/2026')
  assert.equal(relativeDate('lixo', now), '')
})

test('nomes', () => {
  assert.equal(firstName('  Ana Maria Diretora '), 'Ana')
  assert.equal(firstName(undefined), '')
  assert.equal(initials('Ana Maria Diretora'), 'AD')
  assert.equal(initials('ana'), 'A')
  assert.equal(initials(''), '?')
})
