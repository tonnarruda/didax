import { test } from 'node:test'
import assert from 'node:assert/strict'

import { absoluteLink } from './links.js'

test('link do convite sempre completo', () => {
  assert.equal(absoluteLink('https://app.didax.com.br/convite/abc', 'http://x'), 'https://app.didax.com.br/convite/abc')
  assert.equal(absoluteLink('/convite/abc', 'http://localhost:5173'), 'http://localhost:5173/convite/abc')
  assert.equal(absoluteLink('convite/abc', 'http://localhost:5173/'), 'http://localhost:5173/convite/abc')
  assert.equal(absoluteLink('', 'http://x'), '')
  assert.equal(absoluteLink('http://localhost:5173/convite/abc', 'http://outro'), 'http://localhost:5173/convite/abc')
})
