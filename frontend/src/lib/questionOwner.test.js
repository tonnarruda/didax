import assert from 'node:assert/strict'
import { test } from 'node:test'

import { authorLabel, isMine } from './questionOwner.js'

test('isMine e authorLabel: questão própria, de colega e resposta antiga', () => {
  assert.equal(isMine({ mine: true }), true)
  assert.equal(isMine({}), true)
  assert.equal(isMine({ mine: false }), false)
  assert.equal(authorLabel({ mine: true }), '')
  assert.equal(authorLabel({ mine: false, owner_name: 'Prof. Ana' }), 'De Prof. Ana')
  assert.equal(authorLabel({ mine: false }), 'De um colega')
})
