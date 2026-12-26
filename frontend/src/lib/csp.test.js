import assert from 'node:assert/strict'
import { test } from 'node:test'

import { frontCSP } from '../../vite.config.js'

const sources = (name) =>
  frontCSP
    .split(';')
    .map((d) => d.trim().split(/\s+/))
    .find(([d]) => d === name)
    ?.slice(1) ?? []

test('a política do site deixa tocar gravação e mostrar imagem em URL local', () => {
  assert.ok(sources('media-src').includes('blob:'))
  assert.ok(sources('img-src').includes('blob:'))
})

test('script continua só do próprio site', () => {
  assert.deepEqual(sources('script-src'), ["'self'"])
})
