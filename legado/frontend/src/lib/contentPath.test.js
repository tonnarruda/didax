import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { contentHref, typeLabel } from './contentPath.js'

describe('contentHref', () => {
  it('mapeia tipos conhecidos para rotas', () => {
    assert.equal(contentHref({ type: 'plan', id: 'p1' }), '/planos/p1')
    assert.equal(contentHref({ type: 'assessment', id: 'a1' }), '/avaliacoes/a1')
    assert.equal(contentHref({ type: 'material', id: 'm1' }), '/materiais/m1')
    assert.equal(contentHref({ type: 'question', id: 'q1' }), '/banco-de-questoes')
  })

  it('cai no home para item ausente ou tipo desconhecido', () => {
    assert.equal(contentHref(null), '/')
    assert.equal(contentHref(undefined), '/')
    assert.equal(contentHref({ type: 'unknown', id: 'x' }), '/')
  })
})

describe('typeLabel', () => {
  it('expõe rótulos de domínio usados na UI', () => {
    assert.equal(typeLabel.plan, 'Plano')
    assert.equal(typeLabel.assessment, 'Avaliação')
    assert.equal(typeLabel.material, 'Material')
    assert.equal(typeLabel.question, 'Questão')
  })
})
