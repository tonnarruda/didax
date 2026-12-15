import { test } from 'node:test'
import assert from 'node:assert/strict'

import { cx } from './cx.js'

test('cx ignora falsos', () => {
  assert.equal(cx('a', false, null, undefined, '', 'b', 0), 'a b')
  assert.equal(cx(), '')
})
