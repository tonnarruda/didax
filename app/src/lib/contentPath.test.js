import { test } from 'node:test'
import assert from 'node:assert/strict'

import { contentHref, typeLabel } from './contentPath.js'

test('recente da home abre o plano, a avaliação ou o material', () => {
  assert.equal(contentHref({ type: 'plan', id: 'p1' }), '/planos/p1')
  assert.equal(contentHref({ type: 'assessment', id: 'a1' }), '/avaliacoes/a1')
  assert.equal(contentHref({ type: 'material', id: 'm1' }), '/materiais/m1')
  assert.equal(typeLabel.plan, 'Plano')
})
