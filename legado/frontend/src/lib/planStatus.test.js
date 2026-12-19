import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { assessmentStatus, isAwaitingReview, planStatus } from './planStatus.js'

describe('planStatus', () => {
  it('rascunho sem envio é Rascunho', () => {
    assert.deepEqual(planStatus({ status: 'draft' }), { label: 'Rascunho', tone: 'warning' })
  })
  it('rascunho enviado é Em aprovação', () => {
    assert.equal(planStatus({ status: 'draft', awaiting_review: true }).label, 'Em aprovação')
    assert.equal(isAwaitingReview({ status: 'draft', awaiting_review: true }), true)
  })
  it('awaiting_review fora do rascunho não conta', () => {
    assert.equal(planStatus({ status: 'published', awaiting_review: true }).label, 'Publicado')
    assert.equal(isAwaitingReview({ status: 'published', awaiting_review: true }), false)
  })
  it('status desconhecido vira selo neutro com o próprio nome', () => {
    assert.deepEqual(planStatus({ status: 'x' }), { label: 'x', tone: 'neutral' })
  })
})

describe('assessmentStatus', () => {
  it('fala no feminino e mantém o tom do plano', () => {
    assert.deepEqual(assessmentStatus({ status: 'published' }), { label: 'Publicada', tone: 'positive' })
    assert.deepEqual(assessmentStatus({ status: 'archived' }), { label: 'Arquivada', tone: 'neutral' })
    assert.deepEqual(assessmentStatus({ status: 'draft' }), { label: 'Rascunho', tone: 'warning' })
  })
})
