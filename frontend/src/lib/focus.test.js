import { test } from 'node:test'
import assert from 'node:assert/strict'

import { rovingIndex, trapIndex } from './focus.js'

test('foco preso dá a volta nas duas pontas', () => {
  assert.equal(trapIndex(3, 2, false), 0)
  assert.equal(trapIndex(3, 0, true), 2)
  assert.equal(trapIndex(3, 1, false), 2)
  assert.equal(trapIndex(3, 1, true), 0)
  assert.equal(trapIndex(3, -1, false), 0)
  assert.equal(trapIndex(3, -1, true), 2)
  assert.equal(trapIndex(0, 0, false), -1)
  assert.equal(trapIndex(1, 0, false), 0)
})

test('setas andam e pulam desabilitados, com volta', () => {
  const dis = [false, true, false, false]
  assert.equal(rovingIndex('ArrowDown', 0, dis), 2)
  assert.equal(rovingIndex('ArrowDown', 3, dis), 0)
  assert.equal(rovingIndex('ArrowUp', 0, dis), 3)
  assert.equal(rovingIndex('ArrowUp', 2, dis), 0)
  assert.equal(rovingIndex('Home', 3, [true, false, false]), 1)
  assert.equal(rovingIndex('End', 0, [false, false, true]), 1)
  assert.equal(rovingIndex('ArrowRight', 0, dis, 'horizontal'), 2)
  assert.equal(rovingIndex('ArrowLeft', 0, dis, 'horizontal'), 3)
  assert.equal(rovingIndex('ArrowRight', 0, dis), null) // vertical ignora setas laterais
  assert.equal(rovingIndex('a', 0, dis), null)
  assert.equal(rovingIndex('ArrowDown', 0, [true, true]), null)
})
