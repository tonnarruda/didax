import { test } from 'node:test'
import assert from 'node:assert/strict'

import { parseHost } from './host.js'

test('reconhece o host da escola e o do admin', () => {
  assert.deepEqual(parseHost('demo.localhost:5173'), { kind: 'school', slug: 'demo' })
  assert.deepEqual(parseHost('admin.localhost:5173'), { kind: 'admin', slug: '' })
})

test('recusa host sem escola', () => {
  assert.deepEqual(parseHost('localhost:5173'), { kind: 'unknown', slug: '' })
  assert.deepEqual(parseHost('127.0.0.1:5173'), { kind: 'unknown', slug: '' })
  assert.deepEqual(parseHost('www.localhost'), { kind: 'unknown', slug: '' })
})
