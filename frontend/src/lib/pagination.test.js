import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { DEFAULT_PAGE_SIZE, clampPage, normalizePageSize, pageButtons, pageCount, paginate } from './pagination.js'

const list = (n) => Array.from({ length: n }, (_, i) => i + 1)

describe('normalizePageSize', () => {
  it('aceita só 10, 20 e 50; o resto vira 10', () => {
    assert.equal(DEFAULT_PAGE_SIZE, 10)
    assert.equal(normalizePageSize(20), 20)
    assert.equal(normalizePageSize('50'), 50)
    assert.equal(normalizePageSize(6), 10)
    assert.equal(normalizePageSize(null), 10)
    assert.equal(normalizePageSize('abc'), 10)
  })
})

describe('paginate', () => {
  it('primeira página com 10 itens e intervalo 1–10', () => {
    const r = paginate(list(57), 1, 10)
    assert.deepEqual(r.items, list(10))
    assert.equal(r.pages, 6)
    assert.deepEqual([r.from, r.to, r.total], [1, 10, 57])
  })

  it('última página parcial', () => {
    const r = paginate(list(57), 6, 10)
    assert.deepEqual(r.items, [51, 52, 53, 54, 55, 56, 57])
    assert.deepEqual([r.from, r.to], [51, 57])
  })

  it('página além do fim volta para a última (lista encolheu)', () => {
    const r = paginate(list(12), 5, 10)
    assert.equal(r.page, 2)
    assert.deepEqual(r.items, [11, 12])
  })

  it('lista vazia: página 1, intervalo 0–0', () => {
    const r = paginate([], 3, 20)
    assert.deepEqual([r.page, r.pages, r.from, r.to, r.items.length], [1, 1, 0, 0, 0])
  })

  it('o offset dá a numeração global do item', () => {
    assert.equal(paginate(list(57), 3, 20).offset, 40)
  })
})

describe('pageCount e clampPage', () => {
  it('conta páginas e prende a página no intervalo', () => {
    assert.equal(pageCount(0, 10), 1)
    assert.equal(pageCount(50, 50), 1)
    assert.equal(pageCount(51, 50), 2)
    assert.equal(clampPage(0, 30, 10), 1)
    assert.equal(clampPage(9, 30, 10), 3)
  })
})

describe('pageButtons', () => {
  it('até 7 páginas mostra todas', () => {
    assert.deepEqual(pageButtons(1, 5), [1, 2, 3, 4, 5])
  })
  it('no meio mostra vizinhas e reticências dos dois lados', () => {
    assert.deepEqual(pageButtons(6, 12), [1, '…', 5, 6, 7, '…', 12])
  })
  it('no começo e no fim mantém 5 números contíguos', () => {
    assert.deepEqual(pageButtons(1, 12), [1, 2, 3, 4, 5, '…', 12])
    assert.deepEqual(pageButtons(12, 12), [1, '…', 8, 9, 10, 11, 12])
  })
})
