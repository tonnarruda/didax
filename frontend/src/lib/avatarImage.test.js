import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { avatarFileProblem, centerSquare } from './avatarImage.js'

describe('avatarFileProblem', () => {
  it('aceita JPG, PNG e WebP dentro do limite', () => {
    for (const type of ['image/jpeg', 'image/png', 'image/webp']) {
      assert.equal(avatarFileProblem({ type, size: 1000 }), '')
    }
  })

  it('recusa outros tipos, arquivo grande e ausência', () => {
    assert.match(avatarFileProblem({ type: 'image/svg+xml', size: 10 }), /JPG, PNG ou WebP/)
    assert.match(avatarFileProblem({ type: 'image/heic', size: 10 }), /JPG, PNG ou WebP/)
    assert.match(avatarFileProblem({ type: 'image/jpeg', size: 16 * 1024 * 1024 }), /15 MB/)
    assert.equal(avatarFileProblem(null), 'Nenhum arquivo escolhido.')
  })
})

describe('centerSquare', () => {
  it('corta o centro da foto deitada e da em pé', () => {
    assert.deepEqual(centerSquare(400, 200), { sx: 100, sy: 0, side: 200 })
    assert.deepEqual(centerSquare(300, 900), { sx: 0, sy: 300, side: 300 })
    assert.deepEqual(centerSquare(256, 256), { sx: 0, sy: 0, side: 256 })
  })
})
